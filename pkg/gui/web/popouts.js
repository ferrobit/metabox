"use strict";

// NOTE: Windows of dock groups. A tab or a whole group of the dock dropped outside of every window
// of the program gets a window of its own: a popout group of dockview, whose element moves into
// popout.html while its views keep running in this page. In the desktop window (Electron) such a
// window is frameless and its tab strip is its title bar: the empty part of the strip moves the
// window (main.js), and a window released over another window of the program hands its tabs over
// to the group under the cursor (an edge of the group splits it, its middle adds tabs). Ctrl held
// while dragging keeps the window floating. A plain browser gives these windows its own frame and
// cannot tell where they are dragged: tabs go back by dragging them or by closing the window.
// The windows are saved with the layout and open again at start. WebKitGTK and WebView2 open no
// such windows: a saved one comes back as a floating group inside the window.

const popouts = (() => {
  const POPOUT_URL = "popout.html";
  const MAIN_NAME = "main";
  const MIN_WIDTH = 360;
  const MIN_HEIGHT = 240;
  const GRAB_LEFT = 60;
  const GRAB_TOP = 16;
  const DETACH_SHIFT = 32;
  const FLOAT_SHIFT = 60;
  const HOLD_DISTANCE = 4;
  const DRAG_TYPE = "application/x-metabox-dock";
  const OWN_CLASSES = ["popout-window", "popout-frameless", "maximized", "dialog-blocked"];
  const MAIN_CLASSES = ["gui", "maximized", "system-titlebar", "dialog-blocked"];
  const watched = new WeakSet();
  let dragged = null;
  let grab = null;
  let observer = null;

  function shell() {
    return window.metaboxGui || null;
  }

  function supported() {
    const gui = shell();
    return gui ? gui.engine === "electron" : !(window.chrome && window.chrome.webview);
  }

  function frameless() {
    const gui = shell();
    return !!gui && gui.engine === "electron";
  }

  function entries() {
    if (typeof dock === "undefined" || !dock) {
      return [];
    }
    return dock.getPopouts().filter((entry) => entry.window && !entry.window.closed);
  }

  function documents() {
    return entries().map((entry) => entry.window.document);
  }

  function windowOf(group) {
    const entry = group ? entries().find((item) => item.window.document === group.element.ownerDocument) : null;
    return entry ? entry.window : null;
  }

  function groupsOf(child) {
    return dock.groups.filter((group) => group.element.ownerDocument === child.document);
  }

  function nameOf(target) {
    return target === document ? MAIN_NAME : target.defaultView ? target.defaultView.name : "";
  }

  function byName(name) {
    if (name === MAIN_NAME) {
      return window;
    }
    const entry = entries().find((item) => item.window.name === name);
    return entry ? entry.window : null;
  }

  function open(item, box) {
    if (!supported()) {
      return Promise.resolve(false);
    }
    return dock.addPopoutGroup(item, { popoutUrl: POPOUT_URL, position: box });
  }

  function boxAt(rect, x, y) {
    return { left: Math.round(x - GRAB_LEFT), top: Math.round(y - GRAB_TOP),
      width: Math.max(MIN_WIDTH, Math.round(rect.width)), height: Math.max(MIN_HEIGHT, Math.round(rect.height)) };
  }

  // NOTE: The panels of a group move into the window of the first one in the order of their tabs.
  async function openWith(panels, first, box) {
    if (!(await open(first, box))) {
      return false;
    }
    const group = first.group;
    for (const panel of panels) {
      if (panel !== first) {
        panel.api.moveTo({ group });
      }
    }
    if (panels.length > 1) {
      first.api.moveTo({ group, index: panels.indexOf(first) });
    }
    first.api.setActive();
    return true;
  }

  function detach(panel) {
    const rect = panel.group.element.getBoundingClientRect();
    const view = panel.group.element.ownerDocument.defaultView || window;
    return openWith([panel], panel, { left: Math.round(view.screenX + rect.left + DETACH_SHIFT),
      top: Math.round(view.screenY + rect.top + DETACH_SHIFT), width: Math.max(MIN_WIDTH, Math.round(rect.width)),
      height: Math.max(MIN_HEIGHT, Math.round(rect.height)) });
  }

  // NOTE: A tab, or the strip of a group, dropped where no window of the program is. The only tab of
  // a window, or its whole strip, takes the window itself there.
  function tearOff(item, x, y) {
    const group = item.group || item.panel.group;
    const box = boxAt(group.element.getBoundingClientRect(), x, y);
    const child = windowOf(group);
    if (child && (item.group || group.panels.length === 1) && groupsOf(child).length === 1) {
      child.moveTo(box.left, box.top);
      return Promise.resolve(true);
    }
    const panels = item.group ? [...group.panels] : [item.panel];
    return openWith(panels, item.group ? group.activePanel || panels[0] : item.panel, box);
  }

  // NOTE: Where a dragged tab was dropped: the point of the screen and the window of the program
  // there ("" outside of them all) with the point inside it, null when it is not known.
  async function dropPoint(event) {
    const gui = shell();
    if (gui && gui.cursor) {
      return gui.cursor();
    }
    const x = event.screenX;
    const y = event.screenY;
    if (x === 0 && y === 0) {
      return null;
    }
    const inside = [window, ...entries().map((entry) => entry.window)].some((item) => x >= item.screenX &&
      x < item.screenX + item.outerWidth && y >= item.screenY && y < item.screenY + item.outerHeight);
    return inside ? null : { x, y, window: "" };
  }

  // NOTE: A tab dragged into another window of the program, where Chromium did not drop it (X11 may
  // refuse a drop between two windows of one program): it goes where the mark of dockview showed it,
  // or else to the group under the cursor.
  function dropInto(item, point) {
    const host = byName(point.window);
    const source = item.group || item.panel.group;
    if (!host || host.document === source.element.ownerDocument) {
      return;
    }
    const overlay = item.overlay && item.overlay.group && item.overlay.group.element.ownerDocument === host.document ?
      item.overlay : null;
    let place = null;
    if (overlay) {
      place = { group: overlay.group, zone: overlay.kind === "content" ? overlay.position : "center",
        index: overlay.kind === "tab" && overlay.panel ? overlay.group.panels.indexOf(overlay.panel) : undefined };
    } else {
      place = placeOf({ target: point.window, source: nameOf(source.element.ownerDocument), x: point.clientX,
        y: point.clientY });
    }
    if (place) {
      const panels = item.group ? [...source.panels] : [item.panel];
      movePanels(panels, item.group ? source.activePanel : item.panel, place);
    }
  }

  // NOTE: Dockview names the dragged tab or group when a drag starts; a drag that ended outside of
  // every window of the program opens a window there. The drop effect does not tell it: Chromium on
  // X11 reports "move" for a drop on the desktop.
  function dragStarted() {
    dragged = null;
  }

  function dropped() {
    if (dragged) {
      dragged.dropped = true;
    }
  }

  // NOTE: A tab dragged from another window of the program arrives without data (dockview keeps it in
  // the page) and with the effect "none", so the drop would be refused although dockview takes it.
  function draggedOver(event) {
    if (dragged && event.defaultPrevented && event.dataTransfer && event.dataTransfer.dropEffect === "none") {
      event.dataTransfer.dropEffect = "move";
    }
  }

  function dragLeft(event) {
    if (dragged && !event.relatedTarget) {
      dragged.overlay = null;
    }
  }

  async function dragEnded(event) {
    const item = dragged;
    dragged = null;
    if (!item || item.dropped || !supported()) {
      return;
    }
    const point = await dropPoint(event);
    if (point && !point.window) {
      tearOff(item, point.x, point.y);
    } else if (point) {
      dropInto(item, point);
    }
  }

  function grabbable(event) {
    const node = event.target;
    return !!(node.closest && node.closest(".dv-tabs-and-actions-container") &&
      !node.closest(".dv-tab, button, input, select, textarea, a, [data-window-nodrag]"));
  }

  // NOTE: The empty part of the tab strip of a window is its title bar. The window moves with the
  // cursor once the press has moved farther than HOLD_DISTANCE; the strip cannot be dragged as a
  // group there. Ctrl at any moment of the drag keeps the window floating where it is dropped.
  function watchGrab(child) {
    const target = child.document;
    const gui = child.metaboxGui;
    const finish = (event) => {
      if (!grab || grab.child !== child || event.pointerId !== grab.pointer) {
        return;
      }
      if (!grab.moving) {
        grab = null;
        return;
      }
      grab.free = grab.free || event.ctrlKey || event.type === "pointercancel";
      grab.pointer = -1;
      gui.post("drag:end");
    };
    target.addEventListener("pointerdown", (event) => {
      if (grab && grab.child === child && !grab.moving) {
        grab = null;
      }
      if (event.button === 0 && event.pointerType === "mouse" && grabbable(event)) {
        grab = { child, pointer: event.pointerId, x: event.screenX, y: event.screenY, moving: false, free: false,
          place: null };
      }
    }, true);
    target.addEventListener("pointermove", (event) => {
      if (!grab || grab.child !== child || event.pointerId !== grab.pointer) {
        return;
      }
      if (grab.moving) {
        setFree(event.ctrlKey);
        return;
      }
      if (Math.hypot(event.screenX - grab.x, event.screenY - grab.y) < HOLD_DISTANCE) {
        return;
      }
      grab.moving = true;
      grab.free = event.ctrlKey;
      try {
        event.target.setPointerCapture(event.pointerId);
      } catch {
        // NOTE: The element is gone; main.js still ends the move on pointerup or blur.
      }
      menus.closeAll();
      gui.post(`drag:start:${Math.round(event.screenX - grab.x)},${Math.round(event.screenY - grab.y)}`);
    }, true);
    target.addEventListener("pointerup", finish, true);
    target.addEventListener("pointercancel", finish, true);
    target.addEventListener("dragstart", (event) => {
      if (grab && grab.child === child) {
        event.preventDefault();
      }
    }, true);
    // NOTE: The release of Ctrl after the button counts no more: main.js may report the drop later.
    for (const type of ["keydown", "keyup"]) {
      target.addEventListener(type, (event) => {
        if (grab && grab.child === child && grab.moving && grab.pointer !== -1 && event.key === "Control") {
          setFree(type === "keydown");
        }
      }, true);
    }
    target.addEventListener("dblclick", (event) => {
      if (grabbable(event)) {
        gui.post("maximize");
      }
    });
    gui.listeners.push((maximized) => {
      target.documentElement.classList.toggle("maximized", maximized);
      refreshHeaders();
    });
    gui.post("state");
  }

  function setFree(free) {
    if (grab.free !== free) {
      grab.free = free;
      showPlace(free ? null : grab.place);
    }
  }

  function markOf(target, create) {
    let mark = Document.prototype.querySelector.call(target, ":scope > body > .window-drop");
    if (!mark && create) {
      mark = target.createElement("div");
      mark.className = "dock-drop window-drop";
      target.body.append(mark);
    }
    return mark;
  }

  function showPlace(place) {
    for (const target of [document, ...documents()]) {
      const mark = markOf(target, place && place.document === target);
      if (!mark) {
        continue;
      }
      mark.hidden = !place || place.document !== target;
      if (!mark.hidden) {
        Object.assign(mark.style, { left: `${place.left}px`, top: `${place.top}px`, width: `${place.width}px`,
          height: `${place.height}px` });
      }
    }
  }

  // NOTE: Where the tabs of a dragged window would go: the group under the cursor in the window
  // under it and the part of that group, or the editor area when the cursor is over the title bar,
  // the activity bar or the status bar of the main window.
  function placeOf(info) {
    const host = byName(info.target);
    if (!host || host === byName(info.source)) {
      return null;
    }
    const target = host.document;
    const frame = host === window ? document.getElementById("dock") : target.body;
    const place = workbench.dropPlace(frame, info.x, info.y, false);
    if (place && place.group) {
      return { ...place, document: target };
    }
    const group = host === window ? editorGroup(null) : groupsOf(host)[0];
    if (!group) {
      return null;
    }
    const rect = group.element.getBoundingClientRect();
    return { zone: "center", group, left: rect.left, top: rect.top, width: rect.width, height: rect.height,
      document: target };
  }

  // NOTE: The panels keep their order; an edge of the group puts them into a new group next to it.
  function movePanels(panels, active, place) {
    let group = place.group;
    let index = place.index;
    for (const panel of panels) {
      if (place.zone === "center" || group !== place.group) {
        panel.api.moveTo(index === undefined || index < 0 ? { group } : { group, index: index++ });
      } else {
        panel.api.moveTo({ group, position: place.zone });
        group = panel.group;
        index = undefined;
      }
    }
    if (active) {
      active.api.setActive();
    }
  }

  function dockWindow(child, place) {
    const groups = groupsOf(child);
    const panels = groups.flatMap((group) => group.panels);
    const active = (groups.find((group) => group.api.isActive) || groups[0] || {}).activePanel;
    movePanels(panels, active, place);
    if (!child.closed && groupsOf(child).every((item) => item.panels.length === 0)) {
      child.close();
    }
  }

  // NOTE: main.js reports a dragged window: "move" on every step, then "drop" or "cancel".
  function onDock(info) {
    if (!grab || !grab.child || grab.child.name !== info.source) {
      showPlace(null);
      return;
    }
    if (info.phase === "move") {
      grab.place = placeOf(info);
      showPlace(grab.free ? null : grab.place);
      return;
    }
    const place = info.phase === "drop" && !grab.free ? placeOf(info) : null;
    const child = grab.child;
    grab = null;
    showPlace(null);
    if (place) {
      dockWindow(child, place);
    }
  }

  // NOTE: The panel goes back to where panels of its kind live in the main window.
  function dockBack(panel) {
    const side = isSidePanel(panel);
    const bottom = BOTTOM_IDS.includes(panel.id);
    const home = side ? sideGroup() : bottom ? bottomGroup() : null;
    if (home) {
      panel.api.moveTo({ group: home });
    } else {
      const editor = editorGroup(null) || dock.groups.find((group) => group.api.location.type === "grid");
      panel.api.moveTo({ group: editor, position: side ? "left" : bottom ? "bottom" : "center" });
      if (side) {
        panel.group.api.setSize({ width: SIDEBAR_WIDTH });
      } else if (bottom) {
        panel.group.api.setSize({ height: PANEL_HEIGHT });
      }
    }
    panel.api.setActive();
  }

  function paint(child) {
    const target = child.document;
    const own = OWN_CLASSES.filter((name) => target.documentElement.classList.contains(name));
    const classes = [...document.documentElement.classList].filter((name) => !MAIN_CLASSES.includes(name));
    target.documentElement.className = [...classes, ...own].join(" ");
    target.documentElement.setAttribute("style", document.documentElement.getAttribute("style") || "");
    target.body.className = document.body.className;
    for (const node of [...target.head.querySelectorAll("style[data-popout-copy]")]) {
      node.remove();
    }
    for (const node of document.head.querySelectorAll("style")) {
      const copy = target.importNode(node, true);
      copy.removeAttribute("id");
      copy.dataset.popoutCopy = "";
      target.head.append(copy);
    }
    const theme = [...document.body.classList].find((name) => name.startsWith("dockview-theme-"));
    const frame = Document.prototype.querySelector.call(target, ".dv-popout-window");
    if (frame && theme && !frame.classList.contains(theme)) {
      frame.classList.remove(...[...frame.classList].filter((name) => name.startsWith("dockview-theme-")));
      frame.classList.add(theme);
    }
  }

  function watchStyles() {
    if (observer) {
      return;
    }
    observer = new MutationObserver(() => entries().forEach((entry) => paint(entry.window)));
    observer.observe(document.head, { childList: true, subtree: true, characterData: true });
    observer.observe(document.body, { attributes: true, attributeFilter: ["class"] });
    observer.observe(document.documentElement, { attributes: true, attributeFilter: ["class", "style"] });
  }

  function decorate(child) {
    const target = child.document;
    target.documentElement.classList.add("popout-window");
    target.documentElement.classList.toggle("popout-frameless", frameless());
    paint(child);
    watchStyles();
    if (!watched.has(target)) {
      watched.add(target);
      target.addEventListener("dragstart", dragStarted, true);
      target.addEventListener("drop", dropped, true);
      target.addEventListener("dragleave", dragLeft, true);
      target.addEventListener("dragend", dragEnded, true);
      child.addEventListener("dragover", draggedOver);
      target.addEventListener("keydown", handleShortcut);
      target.addEventListener("contextmenu", (event) => {
        if (!event.target.closest("input, textarea")) {
          event.preventDefault();
        }
      });
      menus.watch(child);
      fields.watch(child);
      panelWave.watch(child);
      if (frameless() && child.metaboxGui) {
        watchGrab(child);
      }
    }
    refresh();
  }

  function title(child) {
    const groups = groupsOf(child);
    const active = (groups.find((group) => group.api.isActive) || groups[0] || {}).activePanel;
    return active ? `${active.title} — ${APP_NAME}` : APP_NAME;
  }

  function refresh() {
    for (const entry of entries()) {
      const text = title(entry.window);
      if (entry.window.document.title !== text) {
        entry.window.document.title = text;
      }
    }
  }

  // NOTE: The buttons of a frameless window sit in the tab strip of its group at the top right.
  function controls(group) {
    const child = frameless() ? windowOf(group) : null;
    if (!child || !child.metaboxGui) {
      return null;
    }
    const rect = group.element.getBoundingClientRect();
    if (rect.top > 1 || rect.right < child.innerWidth - 1) {
      return null;
    }
    return { maximized: child.document.documentElement.classList.contains("maximized"),
      post: (name) => child.metaboxGui.post(name) };
  }

  // NOTE: Saved windows of dock groups come back as floating groups where windows cannot be opened.
  function adapt(layout) {
    if (supported() || !layout || !Array.isArray(layout.popoutGroups) || layout.popoutGroups.length === 0) {
      return layout;
    }
    const floating = layout.popoutGroups.map((item, index) => ({ data: item.data,
      position: { left: FLOAT_SHIFT * (index + 1), top: FLOAT_SHIFT * (index + 1),
        width: item.position ? item.position.width : MIN_WIDTH * 2,
        height: item.position ? item.position.height : MIN_HEIGHT * 2 } }));
    layout.floatingGroups = [...(layout.floatingGroups || []), ...floating];
    delete layout.popoutGroups;
    return layout;
  }

  // NOTE: Chromium hands a drag with no data to no other window, not even one of this program: the drag
  // gets data of its own type, which other programs do not take.
  function mark(event) {
    if (event.nativeEvent && event.nativeEvent.dataTransfer) {
      event.nativeEvent.dataTransfer.setData(DRAG_TYPE, event.panel ? event.panel.id : event.group.id);
    }
  }

  function attach() {
    dock.onWillDragPanel((event) => {
      dragged = { panel: event.panel, group: null, dropped: false };
      mark(event);
    });
    dock.onWillDragGroup((event) => {
      dragged = { panel: null, group: event.group, dropped: false };
      mark(event);
    });
    dock.onDidAddPopoutGroup((event) => decorate(event.window));
    dock.onDidRemovePopoutGroup(refresh);
    document.addEventListener("dragstart", dragStarted, true);
    document.addEventListener("drop", dropped, true);
    document.addEventListener("dragleave", dragLeft, true);
    document.addEventListener("dragend", dragEnded, true);
    window.addEventListener("dragover", draggedOver);
    dock.onWillShowOverlay((event) => {
      if (dragged) {
        dragged.overlay = { group: event.group, panel: event.panel, kind: event.kind, position: event.position };
      }
    });
    const gui = shell();
    if (gui && gui.dockListeners) {
      gui.dockListeners.push(onDock);
    }
  }

  return { POPOUT_URL, supported, documents, windowOf, detach, dockBack, refresh, controls, adapt, attach };
})();

# Desktop window

How the desktop window of metabox works on Linux and Windows: engines, dialogs, windows of dock
groups. The rules for the web UI are in `docs/ui-guidelines.md` and `docs/ui-development.md`.

- Linux: `metabox --engine electron` (the default) shows the UI in the Electron installed in the
  system; `--engine native` uses WebKitGTK (`pkg/gui/gui.c`). Electron is searched in this order:
  the variable `METABOX_ELECTRON`, `electron` on `PATH`, the highest versioned `electron<N>` on
  `PATH` (Arch installs `electron37` and so on). If Electron is missing or fails to start,
  metabox opens the WebKitGTK window and shows one popup that recommends installing Electron.
- Windows: always WebView2 of Edge (`pkg/gui/gui_windows.c`); Electron is not built in there and
  `--engine` is ignored.
- Electron is never embedded or downloaded by the build. The Electron shell (`pkg/gui/electron`:
  `main.js`, `preload.js`, `package.json`) is embedded in the Linux binary and written to
  `<user cache>/metabox/electron/app` at start.
- `window.metaboxGui` (window buttons, maximized state, file dialogs) has one API in `gui.c` and
  `preload.js`; change them together. The WebView2 window has no bridge and keeps the system
  title bar.
- Modal dialogs get a system window of their own in Electron and WebView2 (not in WebKitGTK and
  not in a browser): the patched `showModal` in `dialogs.js` opens `dialog.html`, which calls
  `dialogWindows.attach`; the `<dialog>` element moves into that window and back on close, so its
  listeners keep working. `document.getElementById` / `querySelector(All)` of the main page also
  search these windows. Electron allows `dialog.html` in `setWindowOpenHandler` (modal child);
  WebView2 handles `NewWindowRequested` in `gui_windows.c` (owned window, owner disabled).
- Electron runs under XWayland (`--ozone-platform=x11`) whenever `DISPLAY` is set: there a
  dialog gets `WM_TRANSIENT_FOR` and the window manager keeps it above the main window; native
  Wayland Electron does not bind it. `METABOX_OZONE_PLATFORM` (`wayland`, `auto`) overrides it.
- The own title bar (Electron and WebKitGTK) drags the window from any place, buttons included:
  a press that moves 4 px or more on a button, menu or tool of the title bar moves the window and
  its click is swallowed (`watchHold` in `workbench.js`, region `hold`). Electron moves the window
  in `main.js` (`drag:start:<dx>,<dy>` ... `drag:end`), `gui.c` calls `gtk_window_begin_move_drag`.
  Stand: `scripts/dragcheck.js` (X11, xdotool, Electron).
- Windows of dock groups (`popouts.js`, `popout.html`): a tab or a tab strip dropped outside the
  window opens a dockview popout group; Electron makes it a frameless child of the main window
  (`popoutOptions` in `main.js`, preload set explicitly). The page of the popout runs nothing:
  views stay in the main page, their DOM moves there. The empty part of its tab strip is the
  title bar (`drag:start` / `drag:end`); while it moves, `main.js` sends `metabox:dock`
  (`move`, `drop`, `cancel`) with the window under the cursor, the main page marks the drop
  place and moves all panels there on release. Ctrl keeps the window floating.
- A tab dropped into another window: X11 never delivers that HTML5 `drop`, so `dragend` places
  it itself (the last dockview overlay, else `workbench.dropPlace`); `metaboxGui.cursor()` gives
  the screen point and the window under it.
- Popouts are saved in the layout (`popoutGroups`) and reopened at start; the layout is saved on
  `beforeunload` and then frozen, because dockview closes popouts on unload. Where windows are
  not supported (WebKitGTK, WebView2) `popouts.adapt` turns them into floating groups. In a
  browser the menu item "Move to New Window" works, tear-off by drag may hit the popup blocker.
- Menus of `menu.js` open in the document of their target (`menus.watch(window)` per window:
  the main one, a window of a dock group, a window of a dialog); inside a modal dialog a menu is
  a child of the dialog. Electron gives a page no menu in a text field, so `menu.js` draws it
  there; WebKitGTK and WebView2 keep their own. Stand: `scripts/stands/textmenucheck.js`.
  New code that builds DOM for a panel uses `element.ownerDocument`, not `document`.
  Stand: `scripts/windowcheck.js` (X11, xdotool, Electron).

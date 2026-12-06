"use strict";

// NOTE: Server subsystems queue messages; a long poll delivers them to the console or a popup.
const serverMessages = (() => {
  const RETRY_DELAY = 2000;
  const LEVELS = { info: "info", warning: "warning", error: "error" };
  const popups = [];
  let last = 0;
  let current = null;

  function plainText(message) {
    if (!message.html) {
      return message.text;
    }
    return new DOMParser().parseFromString(message.text, "text/html").body.textContent || "";
  }

  function toConsole(message) {
    const text = [message.title, plainText(message), message.details].filter(Boolean).join(": ");
    if (typeof log === "function") {
      log(text, message.level === "error" ? "error" : "info", "server");
    } else {
      console.log(text);
    }
  }

  function buildPopup(message) {
    const tone = LEVELS[message.level] ? message.level : "info";
    const dialog = document.createElement("dialog");
    dialog.className = `server-message server-message-${message.level} tone-${tone}`;
    dialog.dataset.icon = LEVELS[tone];
    const form = document.createElement("form");
    form.method = "dialog";
    const title = document.createElement("h2");
    title.textContent = message.title || APP_NAME;
    const text = document.createElement("div");
    text.className = "server-message-text";
    if (message.html) {
      text.innerHTML = message.text;
    } else {
      text.textContent = message.text;
    }
    const content = [text];
    if (message.details) {
      const details = document.createElement("pre");
      details.className = "server-message-details";
      details.textContent = message.details;
      content.push(details);
    }
    const body = document.createElement("div");
    body.className = "dialog-body server-message-body text-block";
    body.append(messageBody(tone, "", ...content));
    const menu = document.createElement("menu");
    const button = document.createElement("button");
    button.value = "ok";
    button.className = "primary";
    button.textContent = "OK";
    menu.append(button);
    form.append(title, body, menu);
    dialog.append(form);
    dialog.addEventListener("cancel", (event) => event.preventDefault());
    dialog.addEventListener("close", () => {
      dialog.remove();
      current = null;
      fetch(`api/messages/${message.id}/confirm`, { method: "POST" }).catch(() => {});
      showNext();
    });
    return dialog;
  }

  function showNext() {
    if (current || popups.length === 0) {
      return;
    }
    current = buildPopup(popups.shift());
    document.body.append(current);
    current.showModal();
  }

  function deliver(message) {
    if (message.target === "popup") {
      popups.push(message);
      showNext();
    } else {
      toConsole(message);
    }
  }

  async function poll() {
    for (;;) {
      try {
        const response = await fetch(`api/messages?after=${last}`);
        if (!response.ok) {
          throw new Error(`HTTP ${response.status}`);
        }
        for (const message of await response.json()) {
          last = Math.max(last, message.id);
          deliver(message);
        }
      } catch (error) {
        await new Promise((resolve) => setTimeout(resolve, RETRY_DELAY));
      }
    }
  }

  document.addEventListener("DOMContentLoaded", poll);
  return { deliver };
})();

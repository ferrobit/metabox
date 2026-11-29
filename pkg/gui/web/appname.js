"use strict";

// NOTE: The name of the program as the user sees it, the same text as app.Name in pkg/app.
// Files, folders, storage keys and the like keep the lower-case id "metabox".
const APP_NAME = "MetaBox";

document.title = APP_NAME;
document.addEventListener("DOMContentLoaded", () => {
  for (const node of document.querySelectorAll("[data-app-name]")) {
    node.textContent = APP_NAME;
  }
});

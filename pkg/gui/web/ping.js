"use strict";

// NOTE: A worker keeps the one-second ping going when the browser throttles timers in background tabs.
(() => {
  const url = new URL("api/ping", document.baseURI).href;
  const code = `setInterval(() => fetch(${JSON.stringify(url)}, {method: "POST"}).catch(() => {}), 1000);`;
  try {
    new Worker(URL.createObjectURL(new Blob([code], {type: "text/javascript"})));
  } catch (error) {
    setInterval(() => fetch(url, {method: "POST"}).catch(() => {}), 1000);
  }
})();

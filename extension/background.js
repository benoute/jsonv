import { loadWasm } from "./wasm.js";

// --- WASM Runtime ---

let wasmPromise = null;

function getWasm() {
  if (!wasmPromise) {
    wasmPromise = fetch(chrome.runtime.getURL("jsonv.wasm"))
      .then((res) => loadWasm(res))
      .catch((err) => {
        wasmPromise = null;
        throw err;
      });
  }
  return wasmPromise;
}

// Track in-flight header checks so content scripts never race a cold-start service worker.
const pendingByTab = new Map();

// --- Header Detection ---

function tabKey(tabId) {
  return `tab:${tabId}`;
}

async function processHeaders(details) {
  if (
    !details.responseHeaders ||
    details.type !== "main_frame" ||
    details.tabId === -1 ||
    (details.statusCode >= 300 && details.statusCode < 400)
  ) {
    return;
  }

  let contentTypeValue = null;
  for (const header of details.responseHeaders) {
    const name = header.name.toLowerCase();
    if (name === "microsoftsharepointteamservices") {
      // SharePoint serves HTML via its service worker despite an application/json header.
      await chrome.storage.session.remove(tabKey(details.tabId));
      return;
    }
    if (name === "content-type" && header.value) {
      contentTypeValue = header.value;
    }
  }

  if (!contentTypeValue) {
    await chrome.storage.session.remove(tabKey(details.tabId));
    return;
  }

  const wasm = await getWasm();
  if (await wasm.isJSONContentType(contentTypeValue)) {
    await chrome.storage.session.set({ [tabKey(details.tabId)]: details.url });
  } else {
    await chrome.storage.session.remove(tabKey(details.tabId));
  }
}

chrome.webRequest.onHeadersReceived.addListener(
  (details) => {
    if (details.tabId === -1 || details.type !== "main_frame") {
      return;
    }
    const task = processHeaders(details).catch((err) => {
      console.error("[jsonv] header detection failed:", err);
    });
    pendingByTab.set(details.tabId, task);
    task.finally(() => {
      if (pendingByTab.get(details.tabId) === task) {
        pendingByTab.delete(details.tabId);
      }
    });
  },
  { urls: ["<all_urls>"], types: ["main_frame"] },
  ["responseHeaders"],
);

chrome.tabs.onRemoved.addListener((tabId) => {
  pendingByTab.delete(tabId);
  chrome.storage.session.remove(tabKey(tabId)).catch(() => {});
});

// --- Message Handling ---

async function isTabJSON(sender) {
  const url = sender.url;
  if (!url) {
    return false;
  }

  if (url.startsWith("file://") && url.toLowerCase().endsWith(".json")) {
    return true;
  }

  const tabId = sender.tab?.id;
  if (tabId === undefined || tabId === -1) {
    return false;
  }

  const pending = pendingByTab.get(tabId);
  if (pending) {
    await pending;
  }

  const key = tabKey(tabId);
  const stored = await chrome.storage.session.get(key);
  return stored[key] === url;
}

async function handleFormat(raw, sender) {
  const wasm = await getWasm();
  const result = await wasm.formatBody(raw);

  // Inject viewer.css via scripting API so strict host-page CSP (e.g. default-src 'none') never blocks styles.
  let cssInjected = false;
  const tabId = sender.tab?.id;
  if (tabId !== undefined && tabId !== -1) {
    try {
      await chrome.scripting.insertCSS({
        target: { tabId },
        files: ["viewer.css"],
      });
      cssInjected = true;
    } catch {
      cssInjected = false;
    }
  }

  return { ok: result.ok, html: result.html, cssInjected };
}

chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
  if (!message || typeof message !== "object") {
    return;
  }

  if (message.type === "jsonv-check") {
    isTabJSON(sender)
      .then((isJSON) => sendResponse({ isJSON }))
      .catch((err) => {
        console.error("[jsonv] check failed:", err);
        sendResponse({ isJSON: false });
      });
    return true;
  }

  if (message.type === "jsonv-format") {
    handleFormat(message.raw ?? "", sender)
      .then(sendResponse)
      .catch((err) => {
        console.error("[jsonv] format failed:", err);
        sendResponse({ error: String(err) });
      });
    return true;
  }
});

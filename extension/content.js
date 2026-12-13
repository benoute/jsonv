(() => {
  "use strict";

  // --- Anti-FOUC Cloak & Bootstrap ---

  const JSON_MIME_RE = /^application\/(([\w!#$&.\-^+]+\+)?json|x-ndjson|ndjson|jsonl|jsonlines|json-seq)$/i;
  const likelyJSON =
    JSON_MIME_RE.test((document.contentType ?? "").trim()) ||
    (location.protocol === "file:" && /\.(json|ndjson|jsonl)$/i.test(location.pathname));

  let cloakStyle = null;
  let cloakedViaHidden = false;
  let revealTimer = 0;

  // Hide the raw <pre> and paint the viewer background before first paint so JSON
  // pages never flash unstyled raw text (or a white screen in dark mode).
  if (likelyJSON && document.documentElement) {
    cloakStyle = document.createElement("style");
    cloakStyle.id = "jsonv-cloak";
    cloakStyle.textContent =
      "html{background:#fdfdfc!important;color-scheme:light dark}" +
      "@media(prefers-color-scheme:dark){html{background:#222325!important}}" +
      "body{visibility:hidden!important}";
    document.documentElement.appendChild(cloakStyle);
    if (!cloakStyle.sheet) {
      // Strict host-page CSP (e.g. default-src 'none') blocked <style>; fall back
      // to the UA [hidden] attribute until viewer.css is injected.
      document.documentElement.hidden = true;
      cloakedViaHidden = true;
    }
  }

  function uncloak() {
    if (revealTimer) {
      clearTimeout(revealTimer);
      revealTimer = 0;
    }
    if (cloakStyle) {
      cloakStyle.remove();
      cloakStyle = null;
    }
    if (cloakedViaHidden) {
      document.documentElement.hidden = false;
      cloakedViaHidden = false;
    }
  }

  function extractRawText() {
    // Chrome/Brave wraps application/json responses in a top-level <pre> element.
    const pre =
      document.body?.querySelector(":scope > pre") ??
      document.getElementsByTagName("pre")[0];
    return (pre ? pre.textContent : document.body?.textContent) ?? "";
  }

  function bootstrap() {
    if (likelyJSON) {
      // Failsafe so a page can never stay cloaked if the service worker fails.
      revealTimer = window.setTimeout(uncloak, 2000);
      const raw = extractRawText();

      chrome.runtime.sendMessage({ type: "jsonv-render", raw }, (res) => {
        if (chrome.runtime.lastError || !res?.isJSON || res.error) {
          uncloak();
          return;
        }
        renderPage(res, raw, uncloak);
      });
      return;
    }

    chrome.runtime.sendMessage({ type: "jsonv-check" }, (check) => {
      if (chrome.runtime.lastError || !check?.isJSON) {
        return;
      }

      const raw = extractRawText();
      chrome.runtime.sendMessage({ type: "jsonv-format", raw }, (res) => {
        if (chrome.runtime.lastError || !res || res.error) {
          return;
        }
        renderPage(res, raw, null);
      });
    });
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", bootstrap, { once: true });
  } else {
    bootstrap();
  }

  // --- Rendering ---

  function ensureMeta(head, name, content) {
    if (!head.querySelector(`meta[name="${name}"]`)) {
      const meta = document.createElement("meta");
      meta.name = name;
      meta.content = content;
      head.appendChild(meta);
    }
  }

  function renderPage(res, raw, onReady) {
    document.title = res.ok ? document.URL : `${document.URL} - Error`;

    const head = document.head ?? document.documentElement;
    if (!head.querySelector("meta[charset]")) {
      const charset = document.createElement("meta");
      charset.setAttribute("charset", "utf-8");
      head.appendChild(charset);
    }
    ensureMeta(head, "color-scheme", "light dark");

    let pendingCssLink = null;
    if (!res.cssInjected) {
      const link = document.createElement("link");
      link.rel = "stylesheet";
      link.type = "text/css";
      link.href = chrome.runtime.getURL("viewer.css");
      if (onReady) {
        link.addEventListener("load", onReady, { once: true });
        link.addEventListener("error", onReady, { once: true });
        pendingCssLink = link;
      }
      head.appendChild(link);
    }

    document.body.innerHTML = "";
    document.body.classList.add("jsonv-page");

    // Sticky top toolbar (kept outside #json so copying #json produces clean JSON).
    const toolbar = document.createElement("header");
    toolbar.id = "jsonv-toolbar";
    toolbar.setAttribute("role", "toolbar");
    toolbar.setAttribute("aria-label", "JSON Viewer controls");
    toolbar.innerHTML =
      `<div class="jsonv-search-bar">` +
      `<div class="jsonv-search-wrap">` +
      `<input type="text" id="jsonv-search" placeholder="Filter keys & values… (/)" aria-label="Filter JSON keys and values" autocomplete="off" spellcheck="false">` +
      `<span id="jsonv-match-count" class="jsonv-match-count" aria-live="polite"></span>` +
      `<button type="button" data-action="clear-search" class="jsonv-clear-btn" title="Clear search (Esc)" aria-label="Clear search" hidden>×</button>` +
      `</div>` +
      `<button type="button" data-action="case" class="jsonv-standalone-btn" aria-pressed="false" title="Match case">Aa</button>` +
      `<div class="jsonv-group" role="group" aria-label="Match navigation">` +
      `<button type="button" data-action="prev-match" title="Previous match (Shift+Enter)" disabled>↑</button>` +
      `<button type="button" data-action="next-match" title="Next match (Enter)" disabled>↓</button>` +
      `</div>` +
      `</div>` +
      `<div class="jsonv-actions">` +
      `<span id="jsonv-meta" class="jsonv-meta"></span>` +
      `<div class="jsonv-group" role="group" aria-label="Tree controls">` +
      `<button type="button" data-action="collapse-all" title="Collapse all (Left Arrow, or 1–5 for depth)">Collapse</button>` +
      `<button type="button" data-action="expand-all" title="Expand all (Right Arrow)">Expand</button>` +
      `</div>` +
      `<button type="button" data-action="sort-keys" class="jsonv-standalone-btn" aria-pressed="false" title="Sort object keys alphabetically">A–Z</button>` +
      `<button type="button" data-action="copy-raw" class="jsonv-svg-btn" title="Copy entire raw JSON" aria-label="Copy entire raw JSON">` +
      `<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">` +
      `<rect x="5.5" y="5.5" width="8" height="8" rx="1.5"/>` +
      `<path d="M10.5 5.5V3.75A1.25 1.25 0 0 0 9.25 2.5h-5.5A1.25 1.25 0 0 0 2.5 3.75v5.5A1.25 1.25 0 0 0 3.75 10.5H5.5"/>` +
      `</svg>` +
      `</button>` +
      `<button type="button" data-action="download" class="jsonv-svg-btn" title="Download JSON file" aria-label="Download JSON file">` +
      `<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">` +
      `<path d="M8 2.5v7.5"/>` +
      `<path d="M4.75 7.25 8 10.5l3.25-3.25"/>` +
      `<path d="M2.5 11.5v1.5a.75.75 0 0 0 .75.75h9.5a.75.75 0 0 0 .75-.75v-1.5"/>` +
      `</svg>` +
      `</button>` +
      `</div>`;

    const formattedContainer = document.createElement("main");
    formattedContainer.id = "jsonv-formatted";
    formattedContainer.innerHTML = res.html;

    // Bottom node inspector bar for path, value hints, and copy actions.
    const inspector = document.createElement("footer");
    inspector.id = "jsonv-inspector";
    inspector.hidden = true;
    inspector.setAttribute("aria-label", "Selected JSON node");
    inspector.innerHTML =
      `<div class="jsonv-inspector-info">` +
      `<code id="jsonv-path-display" class="jsonv-path-display"></code>` +
      `<span id="jsonv-hint" class="jsonv-hint" hidden></span>` +
      `</div>` +
      `<div class="jsonv-inspector-actions">` +
      `<button type="button" data-action="copy-path" title="Copy JSONPath">Copy Path</button>` +
      `<button type="button" data-action="copy-jq" title="Copy jq selector">Copy jq</button>` +
      `<button type="button" data-action="copy-subtree" title="Copy formatted JSON of this node">Copy JSON</button>` +
      `<button type="button" data-action="copy-value" title="Copy unescaped string value" hidden>Copy Value</button>` +
      `<button type="button" data-action="close-inspector" class="jsonv-icon-btn" title="Clear selection (Esc)" aria-label="Clear selection">×</button>` +
      `</div>`;

    document.body.append(toolbar, formattedContainer, inspector);

    const syncToolbarHeight = () => {
      if (toolbar.offsetHeight > 0) {
        document.body.style.setProperty("--toolbar-h", `${toolbar.offsetHeight}px`);
      }
    };
    syncToolbarHeight();
    if (typeof ResizeObserver !== "undefined") {
      new ResizeObserver(syncToolbarHeight).observe(toolbar);
    }

    installInteractionHandlers(toolbar, formattedContainer, inspector, raw, res.ok);

    if (onReady && !pendingCssLink) {
      onReady();
    }
  }

  // --- Path & Subtree Serialization ---

  function toJqPath(jsonPath) {
    if (!jsonPath || jsonPath === "$") {
      return ".";
    }
    const rest = jsonPath.startsWith("$") ? jsonPath.slice(1) : jsonPath;
    return rest.startsWith(".") ? rest : `.${rest}`;
  }

  function findDirectScalar(li) {
    for (const child of li.children) {
      if (
        child.tagName === "A" ||
        child.classList.contains("string") ||
        child.classList.contains("num") ||
        child.classList.contains("bool") ||
        child.classList.contains("null")
      ) {
        return child;
      }
    }
    return null;
  }

  function findDirectCollapsible(li) {
    for (const child of li.children) {
      if (child.classList.contains("collapsible")) {
        return child;
      }
    }
    return null;
  }

  function findDirectProp(li) {
    for (const child of li.children) {
      if (child.classList.contains("prop")) {
        return child;
      }
    }
    return null;
  }

  // Serialize a DOM <li> value back to exact 2-space indented JSON without float64 loss.
  function serializeLiValue(li, depth) {
    const collapsible = findDirectCollapsible(li);
    if (collapsible) {
      const isObj = collapsible.classList.contains("obj");
      const indent = "  ".repeat(depth);
      const childIndent = "  ".repeat(depth + 1);
      const parts = [];

      for (const child of collapsible.children) {
        if (child.tagName !== "LI") {
          continue;
        }
        const val = serializeLiValue(child, depth + 1);
        if (isObj) {
          const prop = findDirectProp(child);
          const keyLiteral = prop ? prop.textContent : '""';
          parts.push(`${childIndent}${keyLiteral}: ${val}`);
        } else {
          parts.push(`${childIndent}${val}`);
        }
      }

      if (parts.length === 0) {
        return isObj ? "{}" : "[]";
      }
      const open = isObj ? "{" : "[";
      const close = isObj ? "}" : "]";
      return `${open}\n${parts.join(",\n")}\n${indent}${close}`;
    }

    const scalar = findDirectScalar(li);
    if (scalar) {
      return scalar.textContent ?? "";
    }

    // Empty object ("{ }") or empty array ("[ ]") rendered as text nodes.
    let rawText = "";
    for (const node of li.childNodes) {
      if (node.nodeType === Node.TEXT_NODE) {
        rawText += node.nodeValue ?? "";
      }
    }
    if (rawText.includes("{")) {
      return "{}";
    }
    if (rawText.includes("[")) {
      return "[]";
    }
    return "";
  }

  function extractUnescapedString(li) {
    const scalar = findDirectScalar(li);
    if (!scalar) {
      return null;
    }
    if (scalar.tagName !== "A" && !scalar.classList.contains("string")) {
      return null;
    }
    try {
      const parsed = JSON.parse(scalar.textContent ?? "");
      return typeof parsed === "string" ? parsed : null;
    } catch {
      return null;
    }
  }

  const CHECK_ICON_SVG =
    `<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">` +
    `<path d="M3.25 8.5 6.5 11.75 12.75 4.75"/>` +
    `</svg>`;

  async function copyWithFeedback(btn, text) {
    const isIconBtn = btn.classList.contains("jsonv-svg-btn");
    const original = btn.dataset.origHtml ?? (isIconBtn ? btn.innerHTML : btn.textContent);
    btn.dataset.origHtml = original;

    try {
      await navigator.clipboard.writeText(text);
      if (isIconBtn) {
        btn.innerHTML = CHECK_ICON_SVG;
      } else {
        btn.textContent = "Copied!";
      }
      btn.classList.add("copied");
    } catch {
      if (!isIconBtn) {
        btn.textContent = "Failed";
      }
    }

    clearTimeout(Number(btn.dataset.timer || 0));
    btn.dataset.timer = String(
      setTimeout(() => {
        if (isIconBtn) {
          btn.innerHTML = original;
        } else {
          btn.textContent = original;
        }
        btn.classList.remove("copied");
      }, 1100),
    );
  }

  // --- Collapsing Helpers ---

  function setCollapsed(collapser, collapsible, collapsed) {
    collapser.classList.toggle("collapsed", collapsed);
    collapser.setAttribute("aria-expanded", collapsed ? "false" : "true");
    collapsible.classList.toggle("collapsed", collapsed);

    if (collapsed) {
      const count = collapsible.children.length;
      const unit = collapsible.classList.contains("obj")
        ? count === 1 ? "key" : "keys"
        : count === 1 ? "item" : "items";
      collapsible.dataset.summary = `${count} ${unit}`;
    } else {
      delete collapsible.dataset.summary;
    }
  }

  function findPairFromCollapser(collapser) {
    let node = collapser.nextElementSibling;
    while (node && !node.classList.contains("collapsible")) {
      node = node.nextElementSibling;
    }
    return node;
  }

  function findCollapserForList(collapsible) {
    let node = collapsible.previousElementSibling;
    while (node && !node.classList.contains("collapser")) {
      node = node.previousElementSibling;
    }
    return node;
  }

  function collapseAll(root) {
    const collapsers = root.querySelectorAll(".collapser");
    for (const collapser of collapsers) {
      if (collapser.parentElement?.id === "json") {
        continue;
      }
      const collapsible = findPairFromCollapser(collapser);
      if (collapsible) {
        setCollapsed(collapser, collapsible, true);
      }
    }
  }

  function expandAll(root) {
    const collapsers = root.querySelectorAll(".collapser.collapsed");
    for (const collapser of collapsers) {
      const collapsible = findPairFromCollapser(collapser);
      if (collapsible) {
        setCollapsed(collapser, collapsible, false);
      }
    }
  }

  function collapsibleDepth(collapsible, jsonRoot) {
    let depth = 0;
    let cur = collapsible.parentElement;
    while (cur && cur !== jsonRoot) {
      if (cur.classList.contains("collapsible")) {
        depth++;
      }
      cur = cur.parentElement;
    }
    return depth;
  }

  function collapseToDepth(root, maxOpenDepth) {
    const jsonRoot = root.querySelector("#json");
    if (!jsonRoot) {
      return;
    }
    const collapsers = jsonRoot.querySelectorAll(".collapser");
    for (const collapser of collapsers) {
      const collapsible = findPairFromCollapser(collapser);
      if (!collapsible) {
        continue;
      }
      const depth = collapsibleDepth(collapsible, jsonRoot);
      setCollapsed(collapser, collapsible, depth >= maxOpenDepth);
    }
  }

  // --- Metadata, Hints & Download ---

  function formatBytes(bytes) {
    if (bytes < 1024) {
      return `${bytes} B`;
    }
    if (bytes < 1024 * 1024) {
      return `${(bytes / 1024).toFixed(1)} KB`;
    }
    return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
  }

  function pluralize(count, singular, plural) {
    return `${count} ${count === 1 ? singular : plural}`;
  }

  const HEX_COLOR_RE = /^#([0-9a-f]{3}|[0-9a-f]{4}|[0-9a-f]{6}|[0-9a-f]{8})$/i;
  const FUNC_COLOR_RE = /^(rgba?|hsla?)\(\s*[\d.%+\-,\s/]+\)$/i;
  const ISO_DATE_RE = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(:\d{2}(\.\d{1,9})?)?(Z|[+-]\d{2}:?\d{2})$/;

  function renderNodeHint(hintEl, li) {
    hintEl.textContent = "";

    const collapsible = findDirectCollapsible(li);
    if (collapsible) {
      const count = collapsible.children.length;
      const label = collapsible.classList.contains("obj")
        ? pluralize(count, "key", "keys")
        : pluralize(count, "item", "items");
      const bytes = new Blob([serializeLiValue(li, 0)]).size;
      hintEl.textContent = `${label} · ${formatBytes(bytes)}`;
      hintEl.hidden = false;
      return;
    }

    const scalar = findDirectScalar(li);
    if (!scalar) {
      hintEl.hidden = true;
      return;
    }

    if (scalar.classList.contains("num")) {
      const rawNum = (scalar.textContent ?? "").trim();
      if (/^\d{10}$/.test(rawNum) || /^\d{13}$/.test(rawNum)) {
        const n = Number(rawNum);
        const ms = rawNum.length === 10 ? n * 1000 : n;
        // Plausible Unix timestamps between 2000-01-01 and 2100-01-01.
        if (ms >= 946684800000 && ms <= 4102444800000) {
          const d = new Date(ms);
          if (!Number.isNaN(d.getTime())) {
            const utc = d.toISOString().replace(".000Z", "Z");
            hintEl.textContent = `${utc} · local: ${d.toLocaleString()}`;
            hintEl.hidden = false;
            return;
          }
        }
      }
      hintEl.hidden = true;
      return;
    }

    const str = extractUnescapedString(li);
    if (str !== null) {
      const trimmed = str.trim();
      if (HEX_COLOR_RE.test(trimmed) || FUNC_COLOR_RE.test(trimmed)) {
        const swatch = document.createElement("span");
        swatch.className = "jsonv-swatch";
        swatch.style.backgroundColor = trimmed;
        if (swatch.style.backgroundColor) {
          hintEl.append(swatch, document.createTextNode(trimmed));
          hintEl.hidden = false;
          return;
        }
      }

      if (ISO_DATE_RE.test(trimmed)) {
        const d = new Date(trimmed);
        if (!Number.isNaN(d.getTime())) {
          hintEl.textContent = `local: ${d.toLocaleString()}`;
          hintEl.hidden = false;
          return;
        }
      }

      if (str.length > 0) {
        hintEl.textContent = pluralize(str.length, "char", "chars");
        hintEl.hidden = false;
        return;
      }
    }

    hintEl.hidden = true;
  }

  function downloadJSON(raw, isNDJSON) {
    const seg = decodeURIComponent(location.pathname.split("/").pop() || "").replace(/[^a-zA-Z0-9._-]/g, "_");
    const ext = isNDJSON ? ".ndjson" : ".json";
    let filename = `data${ext}`;
    if (seg && seg !== "_" && seg !== ".") {
      filename = /\.(json|ndjson|jsonl)$/i.test(seg) ? seg : `${seg}${ext}`;
    }

    const mime = isNDJSON ? "application/x-ndjson;charset=utf-8" : "application/json;charset=utf-8";
    const blob = new Blob([raw], { type: mime });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
    window.setTimeout(() => URL.revokeObjectURL(url), 1000);
  }

  function expandAncestors(node) {
    let cur = node.parentElement;
    while (cur && cur.id !== "jsonv-formatted") {
      if (cur.classList.contains("collapsible") && cur.classList.contains("collapsed")) {
        const collapser = findCollapserForList(cur);
        if (collapser) {
          setCollapsed(collapser, cur, false);
        }
      }
      cur = cur.parentElement;
    }
  }

  // --- Search Index ---

  function buildSearchIndex(jsonRoot) {
    const entries = [];
    const items = jsonRoot.querySelectorAll("li[data-path]");

    for (const li of items) {
      const propEl = findDirectProp(li);
      const valEl = findDirectScalar(li);

      let keyText = "";
      if (propEl) {
        const rawKey = propEl.textContent ?? "";
        keyText = decodeJSONLiteral(rawKey);
      }

      let valText = "";
      if (valEl) {
        const rawVal = valEl.textContent ?? "";
        const isStr = valEl.tagName === "A" || valEl.classList.contains("string");
        valText = isStr ? decodeJSONLiteral(rawVal) : rawVal;
      }

      // Pre-collect ancestor <li> elements for O(depth) filtering without repeated DOM walks.
      const ancestorLis = [];
      let p = li.parentElement;
      while (p && p !== jsonRoot) {
        if (p.tagName === "LI") {
          ancestorLis.push(p);
        }
        p = p.parentElement;
      }

      entries.push({
        li,
        propEl,
        valEl,
        keyText,
        keyLower: keyText.toLowerCase(),
        valText,
        valLower: valText.toLowerCase(),
        ancestorLis,
      });
    }

    return entries;
  }

  function decodeJSONLiteral(literal) {
    if (literal.length < 2) {
      return literal;
    }
    if (!literal.includes("\\")) {
      return literal.slice(1, -1);
    }
    try {
      const parsed = JSON.parse(literal);
      return typeof parsed === "string" ? parsed : literal.slice(1, -1);
    } catch {
      return literal.slice(1, -1);
    }
  }

  // --- Key Sorting ---

  function syncTrailingCommas(ul) {
    const items = Array.from(ul.children).filter((el) => el.tagName === "LI");
    const lastIdx = items.length - 1;
    for (let i = 0; i < items.length; i++) {
      const li = items[i];
      const last = li.lastChild;
      if (i === lastIdx) {
        if (last?.nodeType === Node.TEXT_NODE && last.nodeValue?.endsWith(",")) {
          const trimmed = last.nodeValue.slice(0, -1);
          if (trimmed.length === 0) {
            last.remove();
          } else {
            last.nodeValue = trimmed;
          }
        }
      } else if (last?.nodeType === Node.TEXT_NODE) {
        if (!last.nodeValue.endsWith(",")) {
          last.nodeValue += ",";
        }
      } else {
        li.appendChild(document.createTextNode(","));
      }
    }
  }

  function applySortKeys(jsonRoot, sorted, originalOrders) {
    const objects = jsonRoot.querySelectorAll("ul.obj");
    for (const ul of objects) {
      let orig = originalOrders.get(ul);
      if (!orig) {
        orig = Array.from(ul.children).filter((el) => el.tagName === "LI");
        originalOrders.set(ul, orig);
      }
      if (orig.length < 2) {
        continue;
      }

      const ordered = sorted
        ? orig
            .map((li) => {
              const prop = findDirectProp(li);
              return { li, key: prop ? decodeJSONLiteral(prop.textContent ?? "") : "" };
            })
            .sort((a, b) => {
              const cmp = a.key.localeCompare(b.key, undefined, { numeric: true, sensitivity: "base" });
              return cmp !== 0 ? cmp : a.key < b.key ? -1 : a.key > b.key ? 1 : 0;
            })
            .map((entry) => entry.li)
        : orig;

      const frag = document.createDocumentFragment();
      for (const li of ordered) {
        frag.appendChild(li);
      }
      ul.appendChild(frag);
      syncTrailingCommas(ul);
    }
  }

  // --- Interaction Handlers ---

  function installInteractionHandlers(toolbar, formattedContainer, inspector, raw, isValidJSON) {
    const jsonRoot = formattedContainer.querySelector("#json");
    const searchInput = toolbar.querySelector("#jsonv-search");
    const clearSearchBtn = toolbar.querySelector('button[data-action="clear-search"]');
    const matchCountEl = toolbar.querySelector("#jsonv-match-count");
    const caseBtn = toolbar.querySelector('button[data-action="case"]');
    const sortBtn = toolbar.querySelector('button[data-action="sort-keys"]');
    const prevBtn = toolbar.querySelector('button[data-action="prev-match"]');
    const nextBtn = toolbar.querySelector('button[data-action="next-match"]');

    const metaEl = toolbar.querySelector("#jsonv-meta");
    const pathDisplay = inspector.querySelector("#jsonv-path-display");
    const hintEl = inspector.querySelector("#jsonv-hint");
    const copyValueBtn = inspector.querySelector('button[data-action="copy-value"]');

    const rootList = jsonRoot?.querySelector(":scope > .collapsible") ?? null;
    const isNDJSON = rootList?.dataset.ndjson === "true";
    const payloadSize = formatBytes(new Blob([raw]).size);
    if (metaEl) {
      if (isValidJSON && rootList) {
        const count = rootList.children.length;
        const unit = isNDJSON
          ? pluralize(count, "record", "records")
          : rootList.classList.contains("obj")
            ? pluralize(count, "key", "keys")
            : pluralize(count, "item", "items");
        metaEl.textContent = `${payloadSize} · ${unit}`;
      } else {
        metaEl.textContent = payloadSize;
      }
    }

    let selectedLi = null;

    // Sort state.
    let keysSorted = false;
    const originalKeyOrders = new WeakMap();

    // Search state.
    let searchIndex = null;
    let caseSensitive = false;
    let matchedTargets = [];
    let activeMatchIdx = -1;
    let searchTimer = 0;

    if (!isValidJSON || !jsonRoot) {
      // Disable search and sort controls on syntax-error pages.
      toolbar.querySelector(".jsonv-search-bar")?.setAttribute("hidden", "");
      sortBtn?.setAttribute("hidden", "");
    }

    // --- Inspector Selection ---

    function selectNode(li) {
      if (selectedLi) {
        selectedLi.classList.remove("jsonv-selected");
      }
      selectedLi = li;

      if (!selectedLi) {
        inspector.hidden = true;
        document.body.classList.remove("jsonv-has-inspector");
        return;
      }

      selectedLi.classList.add("jsonv-selected");
      pathDisplay.textContent = selectedLi.dataset.path ?? "$";
      renderNodeHint(hintEl, selectedLi);
      copyValueBtn.hidden = extractUnescapedString(selectedLi) === null;
      inspector.hidden = false;
      document.body.classList.add("jsonv-has-inspector");
    }

    inspector.addEventListener("click", (evt) => {
      const btn = evt.target instanceof Element ? evt.target.closest("button[data-action]") : null;
      if (!btn) {
        return;
      }

      const action = btn.dataset.action;
      if (action === "close-inspector") {
        selectNode(null);
        return;
      }
      if (!selectedLi) {
        return;
      }

      const jsonPath = selectedLi.dataset.path ?? "$";
      if (action === "copy-path") {
        copyWithFeedback(btn, jsonPath);
      } else if (action === "copy-jq") {
        copyWithFeedback(btn, toJqPath(jsonPath));
      } else if (action === "copy-subtree") {
        copyWithFeedback(btn, serializeLiValue(selectedLi, 0));
      } else if (action === "copy-value") {
        const str = extractUnescapedString(selectedLi);
        if (str !== null) {
          copyWithFeedback(btn, str);
        }
      }
    });

    // --- Search & Filter ---

    const MAX_INLINE_HIGHLIGHTS = 2000;
    const highlightedParents = new Set();

    function highlightSubstrings(el, needle, matchCase) {
      if (highlightedParents.size >= MAX_INLINE_HIGHLIGHTS) {
        return null;
      }

      const needleLen = needle.length;
      if (needleLen === 0) {
        return null;
      }

      // Only touch direct text nodes so quote spans (.q) stay untouched.
      const textNodes = [];
      for (let node = el.firstChild; node; node = node.nextSibling) {
        if (node.nodeType === Node.TEXT_NODE && node.nodeValue) {
          textNodes.push(node);
        }
      }

      let firstMark = null;
      for (const textNode of textNodes) {
        const text = textNode.nodeValue;
        const hay = matchCase ? text : text.toLowerCase();
        let idx = hay.indexOf(needle);
        if (idx === -1) {
          continue;
        }

        const frag = document.createDocumentFragment();
        let last = 0;
        while (idx !== -1) {
          if (idx > last) {
            frag.appendChild(document.createTextNode(text.slice(last, idx)));
          }
          const mark = document.createElement("mark");
          mark.className = "jsonv-hl";
          mark.textContent = text.slice(idx, idx + needleLen);
          frag.appendChild(mark);
          if (!firstMark) {
            firstMark = mark;
          }
          last = idx + needleLen;
          idx = hay.indexOf(needle, last);
        }
        if (last < text.length) {
          frag.appendChild(document.createTextNode(text.slice(last)));
        }

        textNode.replaceWith(frag);
        highlightedParents.add(el);
      }

      return firstMark;
    }

    function clearSearchHighlights() {
      if (!jsonRoot) {
        return;
      }
      for (const parent of highlightedParents) {
        const marks = parent.querySelectorAll("mark.jsonv-hl");
        for (const mark of marks) {
          mark.replaceWith(document.createTextNode(mark.textContent ?? ""));
        }
        parent.normalize();
      }
      highlightedParents.clear();

      for (const el of jsonRoot.querySelectorAll(".jsonv-match, .jsonv-match-active")) {
        el.classList.remove("jsonv-match", "jsonv-match-active");
      }
      for (const li of jsonRoot.querySelectorAll(".jsonv-hit, .jsonv-ancestor")) {
        li.classList.remove("jsonv-hit", "jsonv-ancestor");
      }
      jsonRoot.classList.remove("jsonv-filtering");
      matchedTargets = [];
      activeMatchIdx = -1;
      matchCountEl.textContent = "";
      matchCountEl.classList.remove("empty");
      prevBtn.disabled = true;
      nextBtn.disabled = true;
    }

    function setActiveMatch(idx) {
      if (matchedTargets.length === 0) {
        return;
      }
      if (activeMatchIdx >= 0 && activeMatchIdx < matchedTargets.length) {
        matchedTargets[activeMatchIdx].classList.remove("jsonv-match-active");
      }
      activeMatchIdx = ((idx % matchedTargets.length) + matchedTargets.length) % matchedTargets.length;
      const target = matchedTargets[activeMatchIdx];
      expandAncestors(target);
      target.classList.add("jsonv-match-active");
      target.scrollIntoView({ block: "center", behavior: "smooth" });
      matchCountEl.textContent = `${activeMatchIdx + 1} / ${matchedTargets.length}`;
    }

    function runSearch(jumpToFirst) {
      if (!jsonRoot || !isValidJSON) {
        return;
      }

      const rawQuery = searchInput.value;
      clearSearchBtn.hidden = rawQuery.length === 0;
      if (rawQuery.length === 0) {
        clearSearchHighlights();
        return;
      }

      if (!searchIndex) {
        searchIndex = buildSearchIndex(jsonRoot);
      }

      clearSearchHighlights();

      const needle = caseSensitive ? rawQuery : rawQuery.toLowerCase();

      for (const entry of searchIndex) {
        const keyHit = Boolean(
          entry.propEl && (caseSensitive ? entry.keyText : entry.keyLower).includes(needle),
        );
        const valHit = Boolean(
          entry.valEl && (caseSensitive ? entry.valText : entry.valLower).includes(needle),
        );

        if (!keyHit && !valHit) {
          continue;
        }

        entry.li.classList.add("jsonv-hit");
        expandAncestors(entry.li);
        for (const anc of entry.ancestorLis) {
          anc.classList.add("jsonv-ancestor");
        }

        if (keyHit && entry.propEl) {
          const mark = highlightSubstrings(entry.propEl, needle, caseSensitive);
          if (mark) {
            matchedTargets.push(mark);
          } else {
            entry.propEl.classList.add("jsonv-match");
            matchedTargets.push(entry.propEl);
          }
          // Display the inside of objects/arrays whose key matched.
          expandAll(entry.li);
        }
        if (valHit && entry.valEl) {
          const mark = highlightSubstrings(entry.valEl, needle, caseSensitive);
          if (mark) {
            matchedTargets.push(mark);
          } else {
            entry.valEl.classList.add("jsonv-match");
            matchedTargets.push(entry.valEl);
          }
        }
      }

      jsonRoot.classList.add("jsonv-filtering");

      if (matchedTargets.length === 0) {
        matchCountEl.textContent = "0 / 0";
        matchCountEl.classList.add("empty");
        prevBtn.disabled = true;
        nextBtn.disabled = true;
        return;
      }

      prevBtn.disabled = false;
      nextBtn.disabled = false;
      matchCountEl.textContent = `1 / ${matchedTargets.length}`;
      if (jumpToFirst) {
        setActiveMatch(0);
      }
    }

    function scheduleSearch() {
      clearTimeout(searchTimer);
      // Instant for small trees; light debounce for huge payloads.
      const delay = searchIndex && searchIndex.length > 5000 ? 120 : 25;
      searchTimer = setTimeout(() => runSearch(true), delay);
    }

    searchInput.addEventListener("input", scheduleSearch);

    searchInput.addEventListener("keydown", (evt) => {
      if (evt.key === "Enter") {
        evt.preventDefault();
        if (matchedTargets.length === 0) {
          runSearch(true);
        } else {
          setActiveMatch(activeMatchIdx + (evt.shiftKey ? -1 : 1));
        }
      } else if (evt.key === "Escape") {
        evt.preventDefault();
        if (searchInput.value.length > 0) {
          searchInput.value = "";
          clearSearchBtn.hidden = true;
          clearSearchHighlights();
        } else {
          searchInput.blur();
        }
      }
    });

    // --- Tree Collapse & Selection ---

    function toggleCollapser(collapser, altKey) {
      const collapsible = findPairFromCollapser(collapser);
      if (!collapsible) {
        return;
      }
      const nextCollapsed = !collapser.classList.contains("collapsed");

      if (altKey && collapser.parentElement?.parentElement) {
        // Alt+Click toggles all sibling objects/arrays at the same level.
        const parentList = collapser.parentElement.parentElement;
        for (const item of parentList.children) {
          const sibCollapser = item.querySelector(":scope > .collapser");
          if (sibCollapser) {
            const sibCollapsible = findPairFromCollapser(sibCollapser);
            if (sibCollapsible) {
              setCollapsed(sibCollapser, sibCollapsible, nextCollapsed);
            }
          }
        }
        return;
      }

      setCollapsed(collapser, collapsible, nextCollapsed);
    }

    formattedContainer.addEventListener("click", (evt) => {
      const target = evt.target;
      if (!(target instanceof Element)) {
        return;
      }

      const collapser = target.closest(".collapser");
      if (collapser) {
        evt.stopPropagation();
        toggleCollapser(collapser, evt.altKey);
        return;
      }

      // Clicking directly on a collapsed "…" summary expands it.
      if (target.classList.contains("collapsible") && target.classList.contains("collapsed")) {
        const pair = findCollapserForList(target);
        if (pair) {
          evt.stopPropagation();
          setCollapsed(pair, target, false);
        }
        return;
      }

      // Don't hijack link navigation or text selection drags.
      if (target.closest("a") || window.getSelection()?.toString()) {
        return;
      }

      const li = target.closest("li[data-path]");
      if (li && isValidJSON) {
        selectNode(li === selectedLi ? null : li);
      }
    });

    formattedContainer.addEventListener("keydown", (evt) => {
      const target = evt.target;
      if (!(target instanceof Element) || !target.classList.contains("collapser")) {
        return;
      }
      if (evt.key === "Enter" || evt.key === " ") {
        evt.preventDefault();
        toggleCollapser(target, evt.altKey);
      }
    });

    // --- Global Keyboard Shortcuts ---

    document.addEventListener("keydown", (evt) => {
      const active = document.activeElement;
      const inInput = active instanceof HTMLInputElement || active instanceof HTMLSelectElement || active instanceof HTMLTextAreaElement;

      if ((evt.metaKey || evt.ctrlKey) && evt.key.toLowerCase() === "k" && isValidJSON) {
        evt.preventDefault();
        searchInput.focus();
        searchInput.select();
        return;
      }

      if (!inInput && !evt.ctrlKey && !evt.metaKey && !evt.altKey && evt.key === "/" && isValidJSON) {
        evt.preventDefault();
        searchInput.focus();
        searchInput.select();
        return;
      }

      if (!inInput && !evt.ctrlKey && !evt.metaKey && !evt.altKey && isValidJSON && evt.key >= "1" && evt.key <= "5") {
        evt.preventDefault();
        collapseToDepth(formattedContainer, Number(evt.key));
        return;
      }

      if (!inInput && evt.key === "Escape" && selectedLi) {
        selectNode(null);
      }
    });

    // Global Left/Right arrow shortcuts (matching JSONView behavior).
    document.addEventListener("keyup", (evt) => {
      const active = document.activeElement;
      if (active instanceof HTMLInputElement || active instanceof HTMLSelectElement || active instanceof HTMLTextAreaElement) {
        return;
      }
      if (evt.ctrlKey || evt.shiftKey || evt.altKey || evt.metaKey) {
        return;
      }
      if (evt.key === "ArrowLeft") {
        collapseAll(formattedContainer);
        evt.preventDefault();
      } else if (evt.key === "ArrowRight") {
        expandAll(formattedContainer);
        evt.preventDefault();
      }
    });

    // --- Toolbar Button Actions ---

    toolbar.addEventListener("click", (evt) => {
      const btn = evt.target instanceof Element ? evt.target.closest("button[data-action]") : null;
      if (!btn) {
        return;
      }

      const action = btn.dataset.action;
      if (action === "collapse-all") {
        collapseAll(formattedContainer);
      } else if (action === "expand-all") {
        expandAll(formattedContainer);
      } else if (action === "sort-keys") {
        if (!jsonRoot || !isValidJSON) {
          return;
        }
        keysSorted = !keysSorted;
        sortBtn.classList.toggle("active", keysSorted);
        sortBtn.setAttribute("aria-pressed", keysSorted ? "true" : "false");
        applySortKeys(jsonRoot, keysSorted, originalKeyOrders);
        searchIndex = null;
        if (searchInput.value.length > 0) {
          runSearch(true);
        }
      } else if (action === "copy-raw") {
        copyWithFeedback(btn, raw);
      } else if (action === "download") {
        downloadJSON(raw, isNDJSON);
      } else if (action === "case") {
        caseSensitive = !caseSensitive;
        caseBtn.classList.toggle("active", caseSensitive);
        caseBtn.setAttribute("aria-pressed", caseSensitive ? "true" : "false");
        runSearch(true);
      } else if (action === "clear-search") {
        searchInput.value = "";
        clearSearchBtn.hidden = true;
        clearSearchHighlights();
        searchInput.focus();
      } else if (action === "prev-match") {
        setActiveMatch(activeMatchIdx - 1);
      } else if (action === "next-match") {
        setActiveMatch(activeMatchIdx + 1);
      }
    });
  }
})();

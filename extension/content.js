(() => {
  "use strict";

  // --- Bootstrap ---

  chrome.runtime.sendMessage({ type: "jsonv-check" }, (check) => {
    if (chrome.runtime.lastError || !check?.isJSON) {
      return;
    }

    // Chrome/Brave wraps application/json responses in a top-level <pre> element.
    const pre =
      document.body?.querySelector(":scope > pre") ??
      document.getElementsByTagName("pre")[0];
    const raw = pre ? pre.textContent : (document.body?.textContent ?? "");

    chrome.runtime.sendMessage({ type: "jsonv-format", raw: raw ?? "" }, (res) => {
      if (chrome.runtime.lastError || !res || res.error) {
        return;
      }
      renderPage(res, raw ?? "");
    });
  });

  // --- Rendering ---

  function ensureMeta(name, content) {
    if (!document.head.querySelector(`meta[name="${name}"]`)) {
      const meta = document.createElement("meta");
      meta.name = name;
      meta.content = content;
      document.head.appendChild(meta);
    }
  }

  function renderPage(res, raw) {
    document.title = res.ok ? document.URL : `${document.URL} - Error`;

    if (!document.head.querySelector("meta[charset]")) {
      const charset = document.createElement("meta");
      charset.setAttribute("charset", "utf-8");
      document.head.appendChild(charset);
    }
    ensureMeta("color-scheme", "light dark");

    if (!res.cssInjected) {
      const link = document.createElement("link");
      link.rel = "stylesheet";
      link.type = "text/css";
      link.href = chrome.runtime.getURL("viewer.css");
      document.head.appendChild(link);
    }

    document.body.innerHTML = "";
    document.body.classList.add("jsonv-page");

    // Floating toolbar (kept outside #json so copying #json produces clean JSON).
    const toolbar = document.createElement("div");
    toolbar.id = "jsonv-toolbar";
    toolbar.setAttribute("role", "toolbar");
    toolbar.setAttribute("aria-label", "JSON Viewer controls");
    toolbar.innerHTML =
      `<div class="jsonv-group" role="group" aria-label="View mode">` +
      `<button type="button" data-action="formatted" class="active" aria-pressed="true">Formatted</button>` +
      `<button type="button" data-action="raw" aria-pressed="false">Raw</button>` +
      `</div>` +
      `<div class="jsonv-group" role="group" aria-label="Tree controls">` +
      `<button type="button" data-action="collapse-all" title="Collapse all (Left Arrow)">Collapse</button>` +
      `<button type="button" data-action="expand-all" title="Expand all (Right Arrow)">Expand</button>` +
      `</div>` +
      `<button type="button" data-action="copy" title="Copy raw JSON">Copy</button>`;

    const formattedContainer = document.createElement("div");
    formattedContainer.id = "jsonv-formatted";
    formattedContainer.innerHTML = res.html;

    const rawContainer = document.createElement("pre");
    rawContainer.id = "jsonv-raw";
    rawContainer.hidden = true;

    document.body.append(toolbar, formattedContainer, rawContainer);

    installInteractionHandlers(toolbar, formattedContainer, rawContainer, raw);
  }

  // --- Collapsing & Toolbar ---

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

  function installInteractionHandlers(toolbar, formattedContainer, rawContainer, raw) {
    let rawPopulated = false;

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

    // Global Left/Right arrow shortcuts (matching JSONView behavior).
    document.addEventListener("keyup", (evt) => {
      if (evt.ctrlKey || evt.shiftKey || evt.altKey || evt.metaKey) {
        return;
      }
      if (formattedContainer.hidden) {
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

    // Toolbar actions.
    toolbar.addEventListener("click", async (evt) => {
      const btn = evt.target instanceof Element ? evt.target.closest("button[data-action]") : null;
      if (!btn) {
        return;
      }

      const action = btn.dataset.action;
      if (action === "formatted") {
        formattedContainer.hidden = false;
        rawContainer.hidden = true;
        updateViewButtons(toolbar, "formatted");
      } else if (action === "raw") {
        if (!rawPopulated) {
          rawContainer.textContent = raw;
          rawPopulated = true;
        }
        formattedContainer.hidden = true;
        rawContainer.hidden = false;
        updateViewButtons(toolbar, "raw");
      } else if (action === "collapse-all") {
        if (formattedContainer.hidden) {
          formattedContainer.hidden = false;
          rawContainer.hidden = true;
          updateViewButtons(toolbar, "formatted");
        }
        collapseAll(formattedContainer);
      } else if (action === "expand-all") {
        if (formattedContainer.hidden) {
          formattedContainer.hidden = false;
          rawContainer.hidden = true;
          updateViewButtons(toolbar, "formatted");
        }
        expandAll(formattedContainer);
      } else if (action === "copy") {
        try {
          await navigator.clipboard.writeText(raw);
          const original = btn.textContent;
          btn.textContent = "Copied!";
          btn.classList.add("copied");
          setTimeout(() => {
            btn.textContent = original;
            btn.classList.remove("copied");
          }, 1200);
        } catch {
          btn.textContent = "Failed";
          setTimeout(() => {
            btn.textContent = "Copy";
          }, 1200);
        }
      }
    });
  }

  function updateViewButtons(toolbar, activeAction) {
    for (const action of ["formatted", "raw"]) {
      const btn = toolbar.querySelector(`button[data-action="${action}"]`);
      if (!btn) {
        continue;
      }
      const isActive = action === activeAction;
      btn.classList.toggle("active", isActive);
      btn.setAttribute("aria-pressed", isActive ? "true" : "false");
    }
  }
})();

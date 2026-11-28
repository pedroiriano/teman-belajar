import {enhanceCombo} from "./choices.mjs";
import {initRelationBuilders, hydrateEditModalFromDetail, initAdminInteractiveInspectors, openMediaStudio} from "./admin_builders.mjs";
import {getQuickCommands, toast} from "./ui.mjs";

const SVG_NS = "http://www.w3.org/2000/svg";

function svgEl(tag, attrs = {}) {
  const node = document.createElementNS(SVG_NS, tag);
  for (const [k, v] of Object.entries(attrs)) node.setAttribute(k, String(v));
  return node;
}

/* [6] Unified Toast Stack — delegates to canonical .toasts region in ui.mjs */
export function notifyToast(message, kind = "info") {
  toast(message, kind);
}

/* [13] Centered Blurred Modal + Body Scroll Lock + Focus Restoration (WCAG 2.4.3) + Outside Click Close + Fullscreen Toggle */
function initModals() {
  const modalLaunchers = new WeakMap();
  const syncBodyLock = () => {
    const anyOpen = Boolean(document.querySelector("dialog[open]"));
    document.body.classList.toggle("modal-open", anyOpen);
  };

  for (const dialog of document.querySelectorAll("dialog.tb-modal")) {
    dialog.addEventListener("close", () => {
      dialog.classList.remove("is-fullscreen");
      syncBodyLock();
      const opener = modalLaunchers.get(dialog);
      if (opener && opener.isConnected) opener.focus();
    });
    // Click outside modal card (on native ::backdrop / dialog padding) closes modal
    dialog.addEventListener("click", (event) => {
      if (event.target === dialog) {
        dialog.close();
        syncBodyLock();
      }
    });
    const fsBtn = dialog.querySelector("[data-modal-fullscreen]");
    fsBtn?.addEventListener("click", () => {
      const full = dialog.classList.toggle("is-fullscreen");
      fsBtn.setAttribute("aria-pressed", String(full));
      const label = fsBtn.querySelector("span");
      if (label) label.textContent = full ? "Normal" : "Layar Penuh";
    });
    for (const closeBtn of dialog.querySelectorAll("[data-modal-close]")) {
      closeBtn.addEventListener("click", () => {
        dialog.close();
        syncBodyLock();
      });
    }
  }

  document.addEventListener("click", (event) => {
    const opener = event.target.closest("[data-open-modal]");
    if (!opener) return;
    const targetId = opener.dataset.openModal;
    const dialog = document.getElementById(targetId);
    if (!dialog || typeof dialog.showModal !== "function") return;
    modalLaunchers.set(dialog, opener);

    // Dynamic pre-fill for Edit / Confirm modals via data-* attributes
    const form = dialog.querySelector("form");
    if (form && opener.dataset.formAction) {
      form.action = opener.dataset.formAction;
    }
    if (opener.dataset.modalTitle) {
      const h = dialog.querySelector("[data-modal-title-text]");
      if (h) h.textContent = opener.dataset.modalTitle;
    }
    if (opener.dataset.modalMessage) {
      const p = dialog.querySelector("[data-modal-message-text]");
      if (p) p.textContent = opener.dataset.modalMessage;
    }
    if (form && opener.dataset.prefill) {
      try {
        const data = JSON.parse(opener.dataset.prefill);
        for (const [k, v] of Object.entries(data)) {
          const el = form.elements.namedItem(k);
          if (!el) continue;
          if (el.type === "checkbox") el.checked = Boolean(v);
          else el.value = v ?? "";
          el.dispatchEvent(new Event("change", {bubbles: true}));
          el.dispatchEvent(new Event("input", {bubbles: true}));
        }
      } catch {}
    }

    dialog.showModal();
    syncBodyLock();
    if (opener.dataset.fetchDetail) {
      hydrateEditModalFromDetail(dialog, opener.dataset.fetchDetail, notifyToast);
    }
  });
}

/* [2] Interactive Apex-Style SVG Charts (Hover Tooltip + Click Filter/Navigate) */
function initCharts() {
  for (const host of document.querySelectorAll("[data-apex-chart]")) {
    const rawSpec = host.dataset.chartSpec || host.querySelector("script[data-chart-data]")?.textContent;
    if (!rawSpec) continue;
    let spec;
    try { spec = JSON.parse(rawSpec); } catch { continue; }
    const canvas = host.querySelector("[data-chart-canvas]");
    const tooltip = host.querySelector("[data-chart-tooltip]");
    const statusOut = host.querySelector("[data-chart-readout]");
    if (!canvas || !spec?.items?.length) continue;

    if (spec.type === "donut") {
      renderDonutChart(canvas, tooltip, statusOut, spec);
    } else {
      renderBarChart(canvas, tooltip, statusOut, spec);
    }
  }
}

function renderBarChart(canvas, tooltip, statusOut, spec) {
  const items = spec.items;
  const maxVal = Math.max(1, ...items.map((it) => Number(it.value) || 0));
  const width = 640;
  const height = 250;
  const padL = 42, padR = 16, padT = 22, padB = 54;
  const plotW = width - padL - padR;
  const plotH = height - padT - padB;
  const step = plotW / items.length;
  const barW = Math.min(46, Math.max(18, step * 0.56));

  const svg = svgEl("svg", {
    viewBox: `0 0 ${width} ${height}`,
    class: "apex-svg",
    role: "img",
    "aria-label": spec.title || "Grafik batang interaktif",
  });

  // Gridlines + Y-axis labels
  for (let i = 0; i <= 4; i++) {
    const y = padT + (plotH * i) / 4;
    const val = Math.round(maxVal * (1 - i / 4));
    svg.append(svgEl("line", {x1: padL, y1: y, x2: width - padR, y2: y, class: "apex-grid"}));
    const t = svgEl("text", {x: padL - 8, y: y + 4, "text-anchor": "end", class: "apex-axis"});
    t.textContent = String(val);
    svg.append(t);
  }

  items.forEach((it, idx) => {
    const val = Number(it.value) || 0;
    const barH = Math.max(val > 0 ? 6 : 2, (val / maxVal) * plotH);
    const x = padL + idx * step + (step - barW) / 2;
    const y = padT + plotH - barH;

    const g = svgEl("g", {class: "apex-bar-group", tabindex: "0", role: "button", "aria-label": `${it.label}: ${val} (${it.detail || ""})`});
    const rect = svgEl("rect", {
      x, y, width: barW, height: barH, rx: 7,
      class: `apex-bar tone-${it.tone || "primary"}`,
    });
    const valText = svgEl("text", {x: x + barW / 2, y: Math.max(14, y - 6), "text-anchor": "middle", class: "apex-val"});
    valText.textContent = String(val);
    const labelText = svgEl("text", {x: x + barW / 2, y: height - 18, "text-anchor": "middle", class: "apex-axis"});
    labelText.textContent = it.shortLabel || it.label.slice(0, 12);

    const showTip = () => {
      if (tooltip) {
        tooltip.hidden = false;
        tooltip.textContent = `${it.label}: ${val}${it.detail ? " · " + it.detail : ""}`;
      }
      if (statusOut) statusOut.textContent = `Sorotan: ${it.label} (${val})${it.detail ? " — " + it.detail : ""}`;
    };
    const hideTip = () => { if (tooltip) tooltip.hidden = true; };
    const activate = () => {
      if (statusOut) statusOut.textContent = `Dipilih: ${it.label} (${val})${it.detail ? " — " + it.detail : ""}`;
      notifyToast(`${it.label}: ${val}${it.detail ? " (" + it.detail + ")" : ""}`, "info");
      if (it.href) location.assign(it.href);
    };

    g.addEventListener("mouseenter", showTip);
    g.addEventListener("focus", showTip);
    g.addEventListener("mouseleave", hideTip);
    g.addEventListener("blur", hideTip);
    g.addEventListener("click", activate);
    g.addEventListener("keydown", (e) => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); activate(); } });

    g.append(rect, valText, labelText);
    svg.append(g);
  });

  canvas.replaceChildren(svg);
}

function renderDonutChart(canvas, tooltip, statusOut, spec) {
  const items = spec.items;
  const total = Math.max(1, items.reduce((sum, it) => sum + (Number(it.value) || 0), 0));
  const size = 210, cx = 105, cy = 105, r = 74;
  const circ = 2 * Math.PI * r;
  const svg = svgEl("svg", {viewBox: `0 0 ${size} ${size}`, class: "apex-donut-svg", role: "img", "aria-label": spec.title || "Grafik donat"});

  let offset = 0;
  items.forEach((it) => {
    const val = Number(it.value) || 0;
    const frac = val / total;
    const dash = Math.max(0, frac * circ);
    const seg = svgEl("circle", {
      cx, cy, r, fill: "none", "stroke-width": "24",
      "stroke-dasharray": `${dash} ${circ - dash}`,
      "stroke-dashoffset": String(-offset),
      class: `apex-donut-seg tone-${it.tone || "primary"}`,
      tabindex: "0", role: "button",
      "aria-label": `${it.label}: ${val} (${Math.round(frac * 100)}%)`,
    });
    const show = () => {
      const pct = Math.round(frac * 100);
      if (tooltip) { tooltip.hidden = false; tooltip.textContent = `${it.label}: ${val} (${pct}%)`; }
      if (statusOut) statusOut.textContent = `${it.label}: ${val} (${pct}%)`;
    };
    seg.addEventListener("mouseenter", show);
    seg.addEventListener("focus", show);
    seg.addEventListener("mouseleave", () => { if (tooltip) tooltip.hidden = true; });
    seg.addEventListener("click", () => {
      notifyToast(`${it.label}: ${val} (${Math.round(frac * 100)}%)`, "info");
      if (it.href) location.assign(it.href);
    });
    svg.append(seg);
    offset += dash;
  });

  const centerVal = svgEl("text", {x: cx, y: cy + 4, "text-anchor": "middle", class: "apex-donut-center"});
  centerVal.textContent = spec.centerLabel || String(total);
  const centerSub = svgEl("text", {x: cx, y: cy + 22, "text-anchor": "middle", class: "apex-axis"});
  centerSub.textContent = spec.centerSub || "Total";
  svg.append(centerVal, centerSub);

  const legend = document.createElement("ul");
  legend.className = "apex-legend";
  items.forEach((it) => {
    const li = document.createElement("li");
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "apex-legend-btn";
    const dot = document.createElement("span");
    dot.className = `apex-dot tone-${it.tone || "primary"}`;
    const lbl = document.createElement("span");
    lbl.textContent = `${it.label}: ${it.value}`;
    btn.append(dot, lbl);
    btn.addEventListener("click", () => {
      notifyToast(`${it.label}: ${it.value}`, "info");
      if (it.href) location.assign(it.href);
    });
    li.append(btn);
    legend.append(li);
  });

  canvas.replaceChildren(svg, legend);
}

/* [3] Media Layout Switcher (Symmetric Grid, Bento Grid, List) */
function initMediaViewSwitchers() {
  for (const group of document.querySelectorAll("[data-media-view-group]")) {
    const grid = group.querySelector("[data-media-grid]");
    const buttons = [...group.querySelectorAll("[data-media-view]")];
    if (!grid || !buttons.length) continue;
    const key = "tb-admin-media-view:" + (group.dataset.mediaViewGroup || "default");
    const apply = (mode, announce = false) => {
      grid.dataset.view = mode;
      for (const b of buttons) b.setAttribute("aria-pressed", String(b.dataset.mediaView === mode));
      try { localStorage.setItem(key, mode); } catch {}
      if (announce) {
        const names = {grid: "Kartu Simetris", bento: "Bento Grid", list: "Daftar"};
        notifyToast(`Tampilan media diubah ke ${names[mode] || mode}.`, "info");
      }
    };
    let saved = "grid";
    try { saved = localStorage.getItem(key) || "grid"; } catch {}
    apply(saved, false);
    for (const btn of buttons) {
      btn.addEventListener("click", () => apply(btn.dataset.mediaView, true));
    }
    const filterBar = group.querySelector("[data-admin-media-filter]");
    if (filterBar) {
      const filterBtns = [...filterBar.querySelectorAll("[data-media-type]")];
      const cards = [...grid.querySelectorAll(".admin-media-card")];
      for (const fb of filterBtns) {
        fb.addEventListener("click", () => {
          const wanted = fb.dataset.mediaType || "";
          for (const b of filterBtns) b.setAttribute("aria-pressed", String(b === fb));
          for (const card of cards) {
            card.hidden = Boolean(wanted) && card.dataset.mediaKind !== wanted;
          }
        });
      }
    }
  }
}

/* [4] Exclusive Accordion (Only One Item Open At A Time) */
function initExclusiveAccordions() {
  for (const acc of document.querySelectorAll('[data-accordion="exclusive"]')) {
    const items = [...acc.querySelectorAll(":scope > details")];
    for (const item of items) {
      item.addEventListener("toggle", () => {
        if (!item.open) return;
        for (const sibling of items) {
          if (sibling !== item && sibling.open) sibling.open = false;
        }
      });
    }
  }
}

/* [5] Global Admin Search & Ctrl+K Command Palette (with Executable Quick Commands) */
function initGlobalAdminSearch() {
  const modal = document.getElementById("admin-global-search-modal");
  if (!modal) return;
  const input = modal.querySelector("[data-gsearch-input]");
  const tabs = [...modal.querySelectorAll("[data-gsearch-tab]")];
  const results = modal.querySelector("[data-gsearch-results]");
  let activeTab = "all";
  let activeIdx = -1;
  let timer;
  let ctrl;

  const updateActiveHit = () => {
    const items = [...results.querySelectorAll(".gsearch-hit")];
    items.forEach((el, idx) => {
      el.classList.toggle("is-active", idx === activeIdx);
      if (idx === activeIdx) el.scrollIntoView({block: "nearest"});
    });
  };

  const buildCmdNode = (cmd) => {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "gsearch-hit is-command";
    const left = document.createElement("div");
    const strong = document.createElement("strong");
    strong.textContent = cmd.title;
    const small = document.createElement("small");
    small.textContent = cmd.subtitle;
    left.append(strong, small);
    const badge = document.createElement("span");
    badge.className = "type-tag accent-tag";
    badge.textContent = cmd.badge || "Aksi";
    btn.append(left, badge);
    btn.addEventListener("click", () => {
      modal.close();
      document.body.classList.remove("modal-open");
      if (cmd.run) cmd.run();
      else if (cmd.href) window.location.assign(cmd.href);
    });
    return btn;
  };

  const runSearch = async () => {
    ctrl?.abort();
    ctrl = new AbortController();
    const raw = input.value.trim();
    const isCmdPrefix = raw.startsWith(">");
    const cmdQ = (isCmdPrefix ? raw.slice(1) : raw).trim().toLocaleLowerCase("id");

    const allCmds = getQuickCommands({isAdmin: true});
    const matchedCmds = allCmds.filter((c) => {
      if (!cmdQ) return isCmdPrefix || activeTab === "commands";
      return `${c.title} ${c.subtitle} ${c.keywords}`.toLocaleLowerCase("id").includes(cmdQ);
    });

    if (isCmdPrefix || activeTab === "commands") {
      activeIdx = -1;
      if (!matchedCmds.length) {
        const p = document.createElement("p");
        p.className = "empty";
        p.textContent = "Aksi cepat tidak ditemukan. Coba ketik > sidebar, > gelap, > terang, > buat berita, atau > cetak.";
        results.replaceChildren(p);
        return;
      }
      const frag = document.createDocumentFragment();
      for (const cmd of matchedCmds) frag.append(buildCmdNode(cmd));
      results.replaceChildren(frag);
      return;
    }

    try {
      const resp = await fetch(`/admin/api/search?${new URLSearchParams({q: raw, tab: activeTab})}`, {signal: ctrl.signal});
      if (!resp.ok) return;
      const data = await resp.json();
      const hits = data.results || [];
      const topCmds = raw ? matchedCmds.slice(0, 3) : allCmds.slice(0, 3);
      activeIdx = -1;
      if (!hits.length && !topCmds.length) {
        const p = document.createElement("p");
        p.className = "empty";
        p.textContent = "Tidak ada hasil yang cocok. Coba kata kunci atau ketik '>' untuk aksi cepat.";
        results.replaceChildren(p);
        return;
      }
      const frag = document.createDocumentFragment();
      for (const cmd of topCmds) frag.append(buildCmdNode(cmd));
      for (const hit of hits) {
        const a = document.createElement("a");
        a.className = "gsearch-hit";
        a.href = hit.href;
        const left = document.createElement("div");
        const strong = document.createElement("strong");
        strong.textContent = hit.title;
        const small = document.createElement("small");
        small.textContent = hit.subtitle || hit.href;
        left.append(strong, small);
        const badge = document.createElement("span");
        badge.className = "type-tag";
        badge.textContent = hit.status || hit.category;
        a.append(left, badge);
        frag.append(a);
      }
      results.replaceChildren(frag);
    } catch {}
  };

  for (const tab of tabs) {
    tab.addEventListener("click", () => {
      activeTab = tab.dataset.gsearchTab || "all";
      for (const t of tabs) t.setAttribute("aria-selected", String(t === tab));
      runSearch();
    });
  }
  input?.addEventListener("input", () => {
    clearTimeout(timer);
    timer = setTimeout(runSearch, 140);
  });
  input?.addEventListener("keydown", (event) => {
    const items = [...results.querySelectorAll(".gsearch-hit")];
    if (!items.length) return;
    if (event.key === "ArrowDown") {
      event.preventDefault();
      activeIdx = (activeIdx + 1) % items.length;
      updateActiveHit();
    } else if (event.key === "ArrowUp") {
      event.preventDefault();
      activeIdx = (activeIdx - 1 + items.length) % items.length;
      updateActiveHit();
    } else if (event.key === "Enter" && activeIdx >= 0 && items[activeIdx]) {
      event.preventDefault();
      const target = items[activeIdx];
      if (target.tagName === "BUTTON") target.click();
      else window.location.assign(target.href);
    }
  });

  const openPalette = () => {
    if (!modal.open) {
      modal.showModal();
      document.body.classList.add("modal-open");
    }
    input?.focus();
    runSearch();
  };
  for (const trigger of document.querySelectorAll("[data-open-gsearch]")) {
    trigger.addEventListener("click", openPalette);
  }
  document.addEventListener("keydown", (event) => {
    if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "k") {
      event.preventDefault();
      openPalette();
    }
  });
}

/* [8] Select2 Combo Boxes on All [data-select2] */
function initSelect2All() {
  for (const sel of document.querySelectorAll("select[data-select2]")) {
    enhanceCombo(sel);
  }
}

/* [9] Auto-Save Drafts (Local + Server Sync + Offline Recovery) */
function initAutoSaveForms() {
  const csrf = document.querySelector('meta[name="tb-csrf"]')?.content || "";
  for (const form of document.querySelectorAll("form[data-autosave]")) {
    const key = form.dataset.autosave;
    const storageKey = `tb-admin-draft:v1:${key}`;
    const badge = form.querySelector("[data-autosave-status]");
    const clearBtn = form.querySelector("[data-autosave-clear]");
    let syncTimer;

    const serialize = () => {
      const out = {};
      for (const el of form.elements) {
        if (!el.name || el.name === "csrf_token" || el.type === "file" || el.type === "submit") continue;
        out[el.name] = el.type === "checkbox" ? el.checked : el.value;
      }
      return out;
    };

    const applyDraftData = (data, label) => {
      if (!data || !Object.values(data).some((v) => v && String(v).trim() !== "")) return false;
      for (const [k, v] of Object.entries(data)) {
        const el = form.elements.namedItem(k);
        if (!el || el.type === "file" || el.name === "csrf_token") continue;
        if (el.type === "checkbox") el.checked = Boolean(v);
        else if (!el.value) el.value = v;
      }
      if (badge) badge.textContent = label;
      if (clearBtn) clearBtn.hidden = false;
      return true;
    };

    // Restore saved draft (local first, then cross-device server fallback)
    let restoredLocal = false;
    try {
      const saved = JSON.parse(localStorage.getItem(storageKey) || "null");
      restoredLocal = applyDraftData(saved?.data, "Draf sebelumnya dipulihkan otomatis.");
    } catch {}
    if (!restoredLocal && navigator.onLine) {
      fetch(`/admin/api/drafts/${encodeURIComponent(key)}`, {headers: {Accept: "application/json"}})
        .then((r) => (r.ok ? r.json() : null))
        .then((res) => {
          const payload = res?.payload || res?.data?.payload;
          if (payload) applyDraftData(payload, "Draf tersinkron dari server dipulihkan.");
        })
        .catch(() => {});
    }

    const deleteServerDraft = (keepalive = false) => {
      if (!navigator.onLine || !csrf) return;
      fetch(`/admin/api/drafts/${encodeURIComponent(key)}`, {
        method: "DELETE",
        headers: {"X-CSRF-Token": csrf},
        keepalive,
      }).catch(() => {});
    };

    const saveNow = () => {
      const payload = serialize();
      try {
        localStorage.setItem(storageKey, JSON.stringify({data: payload, updated: Date.now()}));
        if (clearBtn) clearBtn.hidden = false;
        if (badge) {
          badge.textContent = navigator.onLine
            ? "Draf tersimpan otomatis (lokal & sinkron)."
            : "Luring — draf aman tersimpan di perangkat.";
        }
      } catch {}
      clearTimeout(syncTimer);
      if (navigator.onLine && csrf) {
        syncTimer = setTimeout(() => {
          fetch(`/admin/api/drafts/${encodeURIComponent(key)}`, {
            method: "PUT",
            headers: {"Content-Type": "application/json", "X-CSRF-Token": csrf},
            body: JSON.stringify({
              form_key: key, entity_type: key.split("-")[0] || "admin",
              schema_version: 1, payload, client_updated_at: new Date().toISOString(),
            }),
          }).catch(() => {});
        }, 1200);
      }
    };

    form.addEventListener("input", saveNow);
    form.addEventListener("change", saveNow);
    form.addEventListener("submit", () => {
      clearTimeout(syncTimer);
      try { localStorage.removeItem(storageKey); } catch {}
      deleteServerDraft(true);
    });
    clearBtn?.addEventListener("click", () => {
      clearTimeout(syncTimer);
      try { localStorage.removeItem(storageKey); } catch {}
      deleteServerDraft(false);
      form.reset();
      if (badge) badge.textContent = "Draf dibersihkan.";
      clearBtn.hidden = true;
      notifyToast("Draf formulir berhasil dihapus.", "info");
    });
  }
}

/* [10] Client-Side Validation Complementing Server Validation */
function initFormValidation() {
  for (const form of document.querySelectorAll("form[data-validate]")) {
    form.noValidate = true;
    const validateField = (field) => {
      if (!field.name || field.type === "hidden" || field.disabled) return true;
      let errMsg = "";
      if (field.required && !String(field.value || "").trim()) {
        errMsg = "Bidang ini wajib diisi.";
      } else if (field.minLength > 0 && field.value.trim().length > 0 && field.value.trim().length < field.minLength) {
        errMsg = `Minimal ${field.minLength} karakter.`;
      } else if (field.type === "url" && field.value.trim() && !/^https?:\/\//i.test(field.value.trim()) && !field.value.trim().startsWith("/")) {
        errMsg = "Gunakan tautan diawali http://, https://, atau /.";
      } else if (field.type === "email" && field.value.trim() && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(field.value.trim())) {
        errMsg = "Format alamat surel belum valid.";
      }
      field.setAttribute("aria-invalid", String(Boolean(errMsg)));
      let hint = field.parentElement?.querySelector(".field-err-msg");
      if (!hint && errMsg) {
        hint = document.createElement("small");
        hint.className = "field-err-msg";
        field.after(hint);
      }
      if (hint) hint.textContent = errMsg;
      return !errMsg;
    };

    form.addEventListener("blur", (e) => validateField(e.target), true);
    form.addEventListener("input", (e) => {
      if (e.target.getAttribute("aria-invalid") === "true") validateField(e.target);
    });
    form.addEventListener("submit", (event) => {
      let firstBad = null;
      for (const el of form.elements) {
        if (!validateField(el) && !firstBad) firstBad = el;
      }
      if (firstBad) {
        event.preventDefault();
        firstBad.focus();
        notifyToast("Periksa kembali isian yang ditandai merah.", "error");
      }
    });
  }
}

/* [11] Masterpiece Content Editor (Rich Toolbar, Templates, Live Split Preview, Focus Mode) */
function renderSafeMarkdown(host, source) {
  host.replaceChildren();
  const lines = (source || "").split("\n");
  let ul = null, ol = null;
  const appendInline = (el, text) => {
    const re = /\*\*([^*]+)\*\*|\*([^*]+)\*|`([^`]+)`/g;
    let last = 0;
    for (const m of text.matchAll(re)) {
      el.append(text.slice(last, m.index));
      const tag = m[1] ? "strong" : m[2] ? "em" : "code";
      const node = document.createElement(tag);
      node.textContent = m[1] || m[2] || m[3];
      el.append(node);
      last = m.index + m[0].length;
    }
    el.append(text.slice(last));
  };
  for (const raw of lines) {
    const line = raw.trim();
    if (!line) { ul = null; ol = null; continue; }
    if (line.startsWith("- ")) {
      ol = null;
      if (!ul) { ul = document.createElement("ul"); host.append(ul); }
      const li = document.createElement("li");
      appendInline(li, line.slice(2));
      ul.append(li);
      continue;
    }
    if (/^\d+\.\s+/.test(line)) {
      ul = null;
      if (!ol) { ol = document.createElement("ol"); host.append(ol); }
      const li = document.createElement("li");
      appendInline(li, line.replace(/^\d+\.\s+/, ""));
      ol.append(li);
      continue;
    }
    ul = null; ol = null;
    if (line === "---") { host.append(document.createElement("hr")); continue; }
    let el;
    if (line.startsWith("### ")) { el = document.createElement("h4"); appendInline(el, line.slice(4)); }
    else if (line.startsWith("## ")) { el = document.createElement("h3"); appendInline(el, line.slice(3)); }
    else if (line.startsWith("> ")) { el = document.createElement("blockquote"); appendInline(el, line.slice(2)); }
    else { el = document.createElement("p"); appendInline(el, line); }
    host.append(el);
  }
  if (!host.childNodes.length) {
    const empty = document.createElement("p");
    empty.className = "subtle";
    empty.textContent = "Pratinjau langsung akan tampil di sini saat Anda mulai menulis…";
    host.append(empty);
  }
}

function initMasterpieceEditors() {
  const actions = {
    h2: ["## ", "", "Judul Bagian"],
    h3: ["### ", "", "Subjudul"],
    bold: ["**", "**", "teks tebal"],
    italic: ["*", "*", "teks miring"],
    ul: ["- ", "", "Butir daftar"],
    ol: ["1. ", "", "Langkah pertama"],
    quote: ["> ", "", "Kutipan penting"],
    code: ["`", "`", "kode_perintah"],
    link: ["[", "](https://)", "teks tautan"],
    hr: ["\n---\n", "", ""],
    table: ["\n| Kolom 1 | Kolom 2 |\n| --- | --- |\n| Data A | Data B |\n", "", ""],
  };
  const templates = {
    sop: "## Tujuan\nJelaskan tujuan utama panduan kerja ini.\n\n## Langkah Pelaksanaan\n1. Siapkan dokumen rujukan.\n2. Verifikasi kelengkapan sesuai standar.\n3. Catat hasil pada ruang kerja.\n\n> Catatan: Pastikan tidak mencantumkan data pribadi sensitif (UU PDP).",
    news: "## Ringkasan Berita\nSampaikan informasi inti secara ringkas dan faktual.\n\n## Latar Belakang & Dampak\nJelaskan konteks kegiatan, jadwal WIB, serta manfaat bagi peserta.\n\n- Lokasi/Kanal: Teman Belajar\n- Sasaran: Seluruh ASN & Mitra Pembelajaran",
    announcement: "## Informasi Penting\nDiberitahukan kepada seluruh peserta dan pengelola Teman Belajar.\n\n## Jadwal & Tindak Lanjut\n1. Waktu pelaksanaan (WIB).\n2. Langkah yang perlu dilakukan peserta.",
  };

  for (const box of document.querySelectorAll("[data-masterpiece-editor]")) {
    const ta = box.querySelector("textarea");
    if (!ta) continue;
    const toolbar = document.createElement("div");
    toolbar.className = "mp-toolbar";
    const buttons = [
      ["h2", "H2"], ["h3", "H3"], ["bold", "B"], ["italic", "I"],
      ["ul", "• List"], ["ol", "1. List"], ["quote", "❝"], ["code", "</>"],
      ["link", "Tautan"], ["table", "Tabel"], ["hr", "Garis"],
    ];
    for (const [cmd, lbl] of buttons) {
      const b = document.createElement("button");
      b.type = "button";
      b.className = "mp-btn";
      b.dataset.cmd = cmd;
      b.textContent = lbl;
      toolbar.append(b);
    }

    const tplSelect = document.createElement("select");
    tplSelect.className = "mp-tpl-select";
    tplSelect.setAttribute("aria-label", "Sisipkan template konten");
    for (const [val, txt] of [["", "+ Template"], ["sop", "Template SOP/KMS"], ["news", "Template Berita"], ["announcement", "Template Pengumuman"]]) {
      const opt = document.createElement("option");
      opt.value = val; opt.textContent = txt;
      tplSelect.append(opt);
    }
    toolbar.append(tplSelect);

    const mediaBtn = document.createElement("button");
    mediaBtn.type = "button";
    mediaBtn.className = "mp-btn mp-media-btn";
    mediaBtn.dataset.mpMedia = "1";
    mediaBtn.textContent = "+ Media / Berkas";
    mediaBtn.title = "Sisipkan gambar atau berkas dari Pustaka Media maupun Unggah Langsung";
    toolbar.append(mediaBtn);

    const splitBtn = document.createElement("button");
    splitBtn.type = "button";
    splitBtn.className = "mp-btn mp-mode-btn";
    splitBtn.textContent = "Split Preview";
    splitBtn.setAttribute("aria-pressed", "false");
    toolbar.append(splitBtn);

    const workspace = document.createElement("div");
    workspace.className = "mp-workspace";
    const preview = document.createElement("div");
    preview.className = "mp-preview prose";
    preview.hidden = true;

    const statusBar = document.createElement("div");
    statusBar.className = "mp-status";
    const metrics = document.createElement("span");
    const shortcutHint = document.createElement("small");
    shortcutHint.textContent = "Ctrl+B Tebal · Ctrl+I Miring";
    statusBar.append(metrics, shortcutHint);

    ta.before(toolbar, workspace);
    workspace.append(ta, preview);
    workspace.after(statusBar);

    const update = () => {
      const txt = ta.value.trim();
      const words = txt ? txt.split(/\s+/u).length : 0;
      const mins = Math.max(1, Math.ceil(words / 180));
      metrics.textContent = `${words} kata · ${ta.value.length} karakter · ±${mins} mnt baca`;
      if (!preview.hidden) renderSafeMarkdown(preview, ta.value);
    };

    const applyMark = (cmd) => {
      const [left, right, sample] = actions[cmd] || [];
      if (left === undefined) return;
      const s = ta.selectionStart, e = ta.selectionEnd;
      const chosen = ta.value.slice(s, e) || sample;
      const pref = right === "" && s > 0 && ta.value[s - 1] !== "\n" && !left.startsWith("\n") ? "\n" + left : left;
      ta.setRangeText(pref + chosen + right, s, e, "end");
      ta.focus();
      ta.dispatchEvent(new Event("input", {bubbles: true}));
      update();
    };

    toolbar.addEventListener("click", (ev) => {
      const btn = ev.target.closest("[data-cmd]");
      if (btn) applyMark(btn.dataset.cmd);
    });
    mediaBtn.addEventListener("click", () => {
      openMediaStudio({
        initialTab: "library",
        filter: "all",
        title: "Sisipkan Gambar atau Berkas ke Naskah",
        onSelect: (m) => {
          if (!m?.id) return;
          const url = m.url || `/api/v1/media/${m.id}/content`;
          const mime = (m.detected_mime_type || "").toLowerCase();
          const isImg = mime.startsWith("image/") || /\.(png|jpe?g|webp|gif|svg)$/i.test(m.display_filename || "");
          const label = (m.alt_text || m.title || m.display_filename || "Media").replace(/[\[\]]/g, "");
          const snippet = isImg ? `\n![${label}](${url})\n` : `\n[${label}](${url})\n`;
          const s = ta.selectionStart ?? ta.value.length;
          const e = ta.selectionEnd ?? ta.value.length;
          ta.setRangeText(snippet, s, e, "end");
          ta.focus();
          ta.dispatchEvent(new Event("input", {bubbles: true}));
          update();
          notifyToast(`${isImg ? "Gambar" : "Berkas"} "${label}" disisipkan ke naskah.`, "success");
        },
      }, notifyToast);
    });
    tplSelect.addEventListener("change", () => {
      if (!tplSelect.value) return;
      ta.value = (ta.value.trim() ? ta.value + "\n\n" : "") + templates[tplSelect.value];
      tplSelect.value = "";
      ta.dispatchEvent(new Event("input", {bubbles: true}));
      update();
      notifyToast("Template naskah disisipkan ke editor.", "success");
    });
    splitBtn.addEventListener("click", () => {
      const open = preview.hidden;
      preview.hidden = !open;
      workspace.classList.toggle("is-split", open);
      splitBtn.setAttribute("aria-pressed", String(open));
      splitBtn.textContent = open ? "Mode Tulis" : "Split Preview";
      update();
    });
    ta.addEventListener("keydown", (ev) => {
      if ((ev.ctrlKey || ev.metaKey) && ev.key.toLowerCase() === "b") { ev.preventDefault(); applyMark("bold"); }
      if ((ev.ctrlKey || ev.metaKey) && ev.key.toLowerCase() === "i") { ev.preventDefault(); applyMark("italic"); }
    });
    ta.addEventListener("input", update);
    update();
  }
}

/* [12] Dropzone Upload (Server-Authoritative Policy from /admin/api/media/policy per Rule 9A.2) */
function initDropzones() {
  for (const zone of document.querySelectorAll("[data-dropzone-upload]")) {
    const input = zone.querySelector('input[type="file"]');
    const previewList = zone.querySelector("[data-dz-list]");
    const policyNote = zone.querySelector("[data-dz-policy]");
    if (!input || !previewList) continue;

    let policy = {max_bytes: 0, allowed_extensions: []};
    fetch("/admin/api/media/policy")
      .then((r) => (r.ok ? r.json() : null))
      .then((p) => {
        if (!p) return;
        const maxBytes = p.max_file_size_bytes || p.max_bytes || 0;
        const exts = p.allowed_extensions || [];
        policy = {max_bytes: maxBytes, allowed_extensions: exts};
        if (policyNote) {
          const mb = maxBytes ? `${Math.round((maxBytes / (1024 * 1024)) * 10) / 10} MB` : "sesuai kebijakan server";
          policyNote.textContent = `Kebijakan Portal API: maks. ${mb}${exts.length ? " · Format: " + exts.join(", ") : ""}`;
        }
      })
      .catch(() => {});

    const renderFiles = (fileList) => {
      const files = [...fileList];
      previewList.replaceChildren();
      for (const f of files) {
        const li = document.createElement("li");
        li.className = "dz-file-item";
        if (f.type.startsWith("image/")) {
          const img = document.createElement("img");
          const u = URL.createObjectURL(f);
          img.src = u;
          img.alt = "";
          img.className = "dz-thumb";
          img.onload = () => URL.revokeObjectURL(u);
          li.append(img);
        }
        const meta = document.createElement("span");
        meta.textContent = `${f.name} (${Math.max(1, Math.ceil(f.size / 1024))} KB)`;
        li.append(meta);
        if (policy.max_bytes > 0 && f.size > policy.max_bytes) {
          const warn = document.createElement("strong");
          warn.className = "field-err-msg";
          warn.textContent = "Melebihi batas ukuran kebijakan server!";
          li.append(warn);
          notifyToast(`Berkas ${f.name} melebihi batas ukuran server.`, "error");
        }
        previewList.append(li);
      }
      if (files.length) notifyToast(`${files.length} berkas siap diunggah.`, "info");
    };

    input.addEventListener("change", () => renderFiles(input.files));
    zone.addEventListener("dragover", (e) => { e.preventDefault(); zone.classList.add("is-dragging"); });
    zone.addEventListener("dragleave", () => zone.classList.remove("is-dragging"));
    zone.addEventListener("drop", (e) => {
      e.preventDefault();
      zone.classList.remove("is-dragging");
      if (e.dataTransfer?.files?.length) {
        input.files = e.dataTransfer.files;
        renderFiles(input.files);
      }
    });
  }
}

/* [14] Online/Offline Indicator + Copy-to-Clipboard + Server Flash -> Toast Mirror + Mobile Drawer */
function initAdminDrawer() {
  const sidebar = document.getElementById("admin-sidebar");
  const toggle = document.querySelector("[data-admin-drawer-toggle]");
  const closeBtn = document.querySelector("[data-admin-drawer-close]");
  const backdrop = document.querySelector("[data-admin-drawer-backdrop]");
  if (!sidebar) return;

  if (toggle) {
    const setOpen = (open) => {
      sidebar.classList.toggle("is-drawer-open", open);
      toggle.setAttribute("aria-expanded", String(open));
      if (backdrop) backdrop.hidden = !open;
      document.body.classList.toggle("modal-open", open || Boolean(document.querySelector("dialog[open]")));
    };
    toggle.addEventListener("click", () => setOpen(!sidebar.classList.contains("is-drawer-open")));
    closeBtn?.addEventListener("click", () => setOpen(false));
    backdrop?.addEventListener("click", () => setOpen(false));
    document.addEventListener("keydown", (e) => {
      if (e.key === "Escape" && sidebar.classList.contains("is-drawer-open")) setOpen(false);
    });
  }

  // Masterpiece Desktop Collapsible Icon-Only Rail + Persist + Group Memory + Quick Filter + Floating Tooltip
  const root = document.documentElement;
  const collapseBtn = sidebar.querySelector("[data-sidebar-collapse]");
  const groups = [...sidebar.querySelectorAll("details.sb-group")];
  const filterInp = sidebar.querySelector("[data-sidebar-filter]");
  const tooltip = document.getElementById("sb-rail-tooltip");
  const STORAGE_KEY = "tb-admin-sidebar-collapsed";
  const GROUP_KEY = "tb-admin-sidebar-groups";

  const applyCollapsed = (collapsed, persist = true) => {
    if (collapsed) {
      root.dataset.sidebar = "collapsed";
      for (const g of groups) g.open = true; // Keep all icon groups visible in icon-only rail
    } else {
      delete root.dataset.sidebar;
      // Restore saved group states while keeping active group open
      try {
        const saved = JSON.parse(localStorage.getItem(GROUP_KEY) || "{}");
        for (const g of groups) {
          const k = g.dataset.sbGroup;
          if (k && saved[k] === false && !g.querySelector('[aria-current="page"]')) g.open = false;
        }
      } catch {}
    }
    if (collapseBtn) {
      collapseBtn.setAttribute("aria-expanded", String(!collapsed));
      collapseBtn.title = collapsed ? "Lebarkan sidebar (Ctrl+\\)" : "Ciutkan sidebar ke mode ikon (Ctrl+\\)";
    }
    if (tooltip) tooltip.hidden = true;
    if (persist) {
      try { localStorage.setItem(STORAGE_KEY, String(collapsed)); } catch {}
    }
  };

  applyCollapsed(root.dataset.sidebar === "collapsed", false);
  collapseBtn?.addEventListener("click", () => {
    const next = root.dataset.sidebar !== "collapsed";
    applyCollapsed(next, true);
    notifyToast(next ? "Sidebar diciutkan ke mode ikon." : "Sidebar diperlebar.", "info");
  });
  document.addEventListener("keydown", (e) => {
    if ((e.ctrlKey || e.metaKey) && e.key === "\\") {
      e.preventDefault();
      applyCollapsed(root.dataset.sidebar !== "collapsed", true);
    }
  });

  // Persist collapsible group toggles when expanded
  for (const g of groups) {
    g.addEventListener("toggle", () => {
      if (root.dataset.sidebar === "collapsed") return;
      try {
        const saved = JSON.parse(localStorage.getItem(GROUP_KEY) || "{}");
        saved[g.dataset.sbGroup] = g.open;
        localStorage.setItem(GROUP_KEY, JSON.stringify(saved));
      } catch {}
    });
  }

  // Quick sidebar menu filter
  filterInp?.addEventListener("input", () => {
    const q = filterInp.value.trim().toLocaleLowerCase("id");
    for (const g of groups) {
      let visible = 0;
      for (const link of g.querySelectorAll("nav a")) {
        const text = (link.textContent || "").toLocaleLowerCase("id");
        const match = !q || text.includes(q);
        link.hidden = !match;
        if (match) visible += 1;
      }
      g.hidden = visible === 0;
      if (q && visible > 0) g.open = true;
    }
  });

  // Floating rail tooltip (never clipped by sidebar vertical scroll!)
  if (tooltip) {
    const desktopMq = window.matchMedia("(min-width: 67rem)");
    const showTip = (target) => {
      if (!desktopMq.matches || root.dataset.sidebar !== "collapsed") return;
      const tip = target?.dataset?.tip;
      if (!tip) return;
      const r = target.getBoundingClientRect();
      tooltip.textContent = tip;
      tooltip.style.top = `${Math.round(r.top + r.height / 2)}px`;
      tooltip.style.left = `${Math.round(r.right + 12)}px`;
      tooltip.hidden = false;
    };
    const hideTip = () => { tooltip.hidden = true; };
    sidebar.addEventListener("pointerover", (ev) => {
      const el = ev.target.closest("[data-tip]");
      if (el) showTip(el);
    });
    sidebar.addEventListener("pointerout", (ev) => {
      const from = ev.target.closest("[data-tip]");
      const to = ev.relatedTarget?.closest?.("[data-tip]");
      if (from && from !== to) hideTip();
    });
    sidebar.addEventListener("pointerleave", hideTip);
    sidebar.addEventListener("focusin", (ev) => {
      const el = ev.target.closest("[data-tip]");
      if (el) showTip(el);
    });
    sidebar.addEventListener("focusout", hideTip);
    sidebar.addEventListener("scroll", hideTip, {passive: true});
    sidebar.querySelector(".sidebar-inner")?.addEventListener("scroll", hideTip, {passive: true});
  }
}

function initExtras() {
  for (const flash of document.querySelectorAll(".flash-banner")) {
    const kind = flash.classList.contains("is-error") ? "error" : "success";
    notifyToast(flash.textContent.trim(), kind);
    const wrap = flash.closest("[data-server-flash]");
    if (wrap) wrap.hidden = true;
  }
  const netBadge = document.querySelector("[data-net-status]");
  const syncNet = () => {
    if (!netBadge) return;
    netBadge.hidden = navigator.onLine;
  };
  window.addEventListener("online", () => { syncNet(); notifyToast("Koneksi pulih. Draf siap disinkronkan.", "success"); });
  window.addEventListener("offline", () => { syncNet(); notifyToast("Koneksi terputus. Draf diamankan di perangkat.", "warning"); });
  syncNet();

  document.addEventListener("click", async (event) => {
    const copyBtn = event.target.closest("[data-copy]");
    if (!copyBtn) return;
    try {
      await navigator.clipboard.writeText(copyBtn.dataset.copy || "");
      notifyToast("Teks disalin ke papan klip.", "success");
    } catch {
      notifyToast("Gagal menyalin ke papan klip.", "error");
    }
  });
}

async function initAdminSidebarBadges() {
  const badges = [...document.querySelectorAll("[data-sb-badge]")];
  if (!badges.length) return;
  try {
    const resp = await fetch("/admin/api/sidebar-badges", {headers: {Accept: "application/json"}});
    if (!resp.ok) return;
    const data = await resp.json();
    for (const el of badges) {
      const key = el.dataset.sbBadge;
      const count = Number(data[key] || 0);
      if (count <= 0) {
        el.hidden = true;
        continue;
      }
      el.textContent = count > 99 ? "99+" : String(count);
      el.hidden = false;
      el.classList.toggle("is-danger", key === "review_queue" && Number(data.sla_breached || 0) > 0);
      const link = el.closest("a[data-tip]");
      if (link) {
        const base = link.dataset.tipBase || link.dataset.tip || "";
        link.dataset.tipBase = base;
        link.dataset.tip = `${base} · ${count} menunggu`;
      }
    }
  } catch {}
}

function initWorkflowAndReportSwitchers() {
  for (const group of document.querySelectorAll("[data-wf-view-group]")) {
    const buttons = [...group.querySelectorAll("[data-wf-view]")];
    const panes = [...group.querySelectorAll("[data-wf-pane]")];
    if (!buttons.length || !panes.length) continue;
    const key = "tb-admin-workflow-view";
    const apply = (mode) => {
      for (const b of buttons) b.setAttribute("aria-pressed", String(b.dataset.wfView === mode));
      for (const p of panes) p.hidden = p.dataset.wfPane !== mode;
      try { localStorage.setItem(key, mode); } catch {}
    };
    let saved = "board";
    try { saved = localStorage.getItem(key) || "board"; } catch {}
    apply(saved === "table" ? "table" : "board");
    for (const btn of buttons) {
      btn.addEventListener("click", () => apply(btn.dataset.wfView));
    }
  }

  for (const hub of document.querySelectorAll("[data-report-tabs]")) {
    const tabs = [...hub.querySelectorAll("[data-report-tab]")];
    const panes = [...hub.querySelectorAll("[data-report-pane]")];
    if (!tabs.length || !panes.length) continue;
    const activate = (id) => {
      for (const t of tabs) t.setAttribute("aria-selected", String(t.dataset.reportTab === id));
      for (const p of panes) p.hidden = p.dataset.reportPane !== id;
    };
    for (const t of tabs) {
      t.addEventListener("click", () => activate(t.dataset.reportTab));
    }
  }
}

export function initAdminStudio() {
  initAdminDrawer();
  initAdminSidebarBadges();
  initModals();
  initCharts();
  initMediaViewSwitchers();
  initWorkflowAndReportSwitchers();
  initExclusiveAccordions();
  initGlobalAdminSearch();
  initSelect2All();
  initAutoSaveForms();
  initFormValidation();
  initMasterpieceEditors();
  initDropzones();
  initRelationBuilders(notifyToast);
  initAdminInteractiveInspectors(notifyToast);
  initExtras();
}

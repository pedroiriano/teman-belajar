export function toast(message, kind = "info") {
  if (!message) return;
  let host = document.querySelector(".toasts");
  if (!host) {
    host = document.createElement("div");
    host.className = "toasts";
    host.setAttribute("role", "status");
    host.setAttribute("aria-live", "polite");
    host.setAttribute("aria-atomic", "true");
    document.body.append(host);
  }
  const item = document.createElement("p");
  item.className = `tb-toast is-${kind}`;
  const text = document.createElement("span");
  text.textContent = message;
  const close = document.createElement("button");
  close.type = "button";
  close.className = "tb-toast-close";
  close.setAttribute("aria-label", "Tutup notifikasi");
  close.textContent = "×";
  close.addEventListener("click", () => item.remove());
  item.append(text, close);
  while (host.children.length >= 3) host.firstElementChild.remove();
  host.append(item);
  setTimeout(() => item.remove(), 4200);
}

const moodNames = {pagi: "Pagi", teduh: "Teduh", senja: "Senja"};
const root = document.documentElement;
const dialogs = [...document.querySelectorAll("dialog")];
const launchers = new WeakMap();
const header = document.querySelector("[data-top]");
const menus = header ? [...header.querySelectorAll("[data-nav-menu]")] : [];
const primaryHoverMenus = header ? [...header.querySelectorAll(".site-nav [data-nav-menu]")] : [];
const hoverTimers = new WeakMap();
const canDesktopHover = window.matchMedia && window.matchMedia("(hover: hover) and (pointer: fine)").matches;

for (const menu of menus) {
  menu.addEventListener("toggle", () => {
    if (!menu.open) return;
    for (const other of menus) if (other !== menu) other.open = false;
  });
}
if (canDesktopHover) {
  for (const menu of primaryHoverMenus) {
    menu.addEventListener("pointerenter", (event) => {
      if (event.pointerType !== "mouse") return;
      const timer = hoverTimers.get(menu);
      if (timer) {
        clearTimeout(timer);
        hoverTimers.delete(menu);
      }
      for (const other of menus) {
        if (other !== menu) {
          const otherTimer = hoverTimers.get(other);
          if (otherTimer) {
            clearTimeout(otherTimer);
            hoverTimers.delete(other);
          }
          other.open = false;
        }
      }
      menu.open = true;
    });
    menu.addEventListener("pointerleave", (event) => {
      if (event.pointerType !== "mouse") return;
      const prev = hoverTimers.get(menu);
      if (prev) clearTimeout(prev);
      const timer = setTimeout(() => {
        if (!menu.matches(":focus-within")) menu.open = false;
        hoverTimers.delete(menu);
      }, 160);
      hoverTimers.set(menu, timer);
    });
  }
}
document.addEventListener("pointerdown", (event) => {
  for (const menu of menus) if (menu.open && !menu.contains(event.target)) menu.open = false;
});
document.addEventListener("keydown", (event) => {
  if (event.key !== "Escape") return;
  const menu = menus.find((item) => item.open && item.contains(document.activeElement));
  if (!menu) return;
  menu.open = false;
  menu.querySelector("summary")?.focus();
});

const hero = document.querySelector("[data-hero]");
if (header) {
  const threshold = hero ? 32 : 8;
  const updateHeader = () => header.toggleAttribute("data-scrolled", window.scrollY > threshold);
  updateHeader();
  window.addEventListener("scroll", updateHeader, {passive: true});
}
if (hero) {
  import("./carousel.mjs").then(({enhanceCarousel}) => enhanceCarousel(hero));
}
if (document.querySelector("video[data-antiskip-video], form[data-antiskip-read-form]")) {
  import("./antiskip.mjs?v=20261128f").then(({enhanceAntiSkip}) => enhanceAntiSkip(toast));
}

for (const image of document.querySelectorAll("img[data-image-fallback]")) {
  const useFallback = () => {
    image.src = image.dataset.imageFallback;
    delete image.dataset.imageFallback;
  };
  if (image.complete && image.naturalWidth === 0) useFallback();
  else image.addEventListener("error", useFallback, {once: true});
}

const syncDialogBodyLock = () => {
  document.body.classList.toggle("modal-open", Boolean(document.querySelector("dialog[open]")));
};

for (const dialog of dialogs) {
  dialog.addEventListener("click", (event) => {
    if (event.target !== dialog) return;
    const bounds = dialog.getBoundingClientRect();
    if (event.clientX < bounds.left || event.clientX > bounds.right ||
        event.clientY < bounds.top || event.clientY > bounds.bottom) dialog.close();
  });
  dialog.addEventListener("close", () => {
    delete dialog.dataset.expanded;
    const toggle = dialog.querySelector("[data-expand]");
    if (toggle) {
      toggle.setAttribute("aria-pressed", "false");
      toggle.textContent = "Layar penuh";
    }
    syncDialogBodyLock();
    const opener = launchers.get(dialog);
    if (opener && opener.isConnected) opener.focus();
  });
}

document.addEventListener("click", (event) => {
  const trigger = event.target.closest("[data-open], [data-close], [data-expand]");
  if (!trigger) return;
  const target = trigger.hasAttribute("data-open") ? document.getElementById(trigger.dataset.open) : trigger.closest("dialog");
  if (!(target instanceof HTMLDialogElement)) return;
  if (trigger.hasAttribute("data-open") && !target.open) {
    launchers.set(target, trigger);
    target.showModal();
    syncDialogBodyLock();
  } else if (trigger.hasAttribute("data-close")) {
    target.close();
  } else if (trigger.hasAttribute("data-expand")) {
    const expanded = target.toggleAttribute("data-expanded");
    trigger.setAttribute("aria-pressed", String(expanded));
    trigger.textContent = expanded ? "Kembalikan ukuran" : "Layar penuh";
  }
});

const syncMoodLabel = () => {
  const current = moodNames[root.dataset.mood] || moodNames.pagi;
  for (const label of document.querySelectorAll("[data-mood-label]")) label.textContent = current;
};
syncMoodLabel();

const appearance = document.querySelector("#appearance");
export function applyAppearance({mode, mood, compact} = {}, announce = true) {
  if (mode && ["system", "light", "dark"].includes(mode)) root.dataset.mode = mode;
  if (mood && ["pagi", "teduh", "senja"].includes(mood)) root.dataset.mood = mood;
  if (typeof compact === "boolean") root.dataset.compact = String(compact);
  const currentMode = root.dataset.mode || "system";
  root.dataset.resolvedMode = currentMode === "dark" || (currentMode === "system" && window.matchMedia?.("(prefers-color-scheme: dark)").matches) ? "dark" : "light";
  syncMoodLabel();
  if (appearance) {
    for (const key of ["mode", "mood"]) {
      const option = [...appearance.querySelectorAll(`input[name="${key}"]`)].find((input) => input.value === root.dataset[key]);
      if (option) option.checked = true;
    }
    const cInp = appearance.querySelector('[name="compact"]');
    if (cInp) cInp.checked = root.dataset.compact === "true";
  }
  try {
    localStorage.setItem("tb-native-ui-appearance", JSON.stringify({
      mode: root.dataset.mode || "system", mood: root.dataset.mood || "pagi", compact: root.dataset.compact === "true",
    }));
  } catch {}
  if (announce) {
    const modeTxt = root.dataset.mode === "dark" ? "Gelap" : root.dataset.mode === "light" ? "Terang" : "Sistem";
    toast(`Tampilan diperbarui: ${modeTxt} · Suasana ${moodNames[root.dataset.mood] || "Pagi"}.`);
  }
}

export function getQuickCommands({isAdmin = false} = {}) {
  const cmds = [
    {
      id: "cmd-dark", title: "Ganti ke Mode Gelap", subtitle: "Aktifkan tampilan gelap ramah mata", keywords: "tema gelap dark mode malam",
      badge: "Aksi Cepat", run: () => applyAppearance({mode: "dark"}),
    },
    {
      id: "cmd-light", title: "Ganti ke Mode Terang", subtitle: "Aktifkan tampilan terang siang hari", keywords: "tema terang light mode siang",
      badge: "Aksi Cepat", run: () => applyAppearance({mode: "light"}),
    },
    {
      id: "cmd-system", title: "Ikuti Tema Sistem Perangkat", subtitle: "Otomatis mengikuti preferensi OS", keywords: "tema sistem auto default",
      badge: "Aksi Cepat", run: () => applyAppearance({mode: "system"}),
    },
    {
      id: "cmd-mood-pagi", title: "Tema Suasana: Pagi", subtitle: "Biru kabut segar & jernih", keywords: "suasana pagi mood warna biru",
      badge: "Suasana", run: () => applyAppearance({mood: "pagi"}),
    },
    {
      id: "cmd-mood-teduh", title: "Tema Suasana: Teduh", subtitle: "Batu hangat & linen tenang", keywords: "suasana teduh mood hangat krem",
      badge: "Suasana", run: () => applyAppearance({mood: "teduh"}),
    },
    {
      id: "cmd-mood-senja", title: "Tema Suasana: Senja", subtitle: "Lavender redup & elegan", keywords: "suasana senja mood ungu lavender",
      badge: "Suasana", run: () => applyAppearance({mood: "senja"}),
    },
    {
      id: "cmd-appearance", title: "Buka Pengaturan Tampilan", subtitle: "Sesuaikan mode, suasana, dan kerapatan", keywords: "tampilan pengaturan appearance",
      badge: "Dialog", run: () => document.getElementById("appearance")?.showModal(),
    },
    {
      id: "cmd-print", title: "Cetak / Simpan PDF Halaman Ini", subtitle: "Format cetak bersih tanpa bilah navigasi", keywords: "cetak print pdf dokumen",
      badge: "Aksi Cepat", run: () => window.print(),
    },
    {
      id: "cmd-copy-url", title: "Salin Tautan Halaman Ini", subtitle: "Salin URL aktif ke papan klip", keywords: "salin tautan link bagikan share url",
      badge: "Aksi Cepat", run: () => navigator.clipboard?.writeText(window.location.href).then(() => toast("Tautan halaman disalin.")).catch(() => {}),
    },
    {
      id: "cmd-shortcuts", title: "Lihat Panduan Pintasan Keyboard (?)", subtitle: "Daftar lengkap pintasan navigasi cepat", keywords: "pintasan keyboard shortcut bantuan ?",
      badge: "Dialog", run: () => document.getElementById("shortcuts-modal")?.showModal(),
    },
  ];
  if (isAdmin) {
    cmds.unshift(
      {
        id: "cmd-sidebar", title: "Ciutkan / Lebarkan Sidebar Admin (Ctrl+\\)", subtitle: "Beralih antara sidebar lengkap dan mode ikon", keywords: "sidebar menu ciutkan tutup buka ikon rail",
        badge: "Studio", run: () => document.querySelector("[data-sidebar-collapse]")?.click(),
      },
      {
        id: "cmd-review", title: "Buka Antrean Peninjauan (SLA)", subtitle: "Tinjau konten menunggu persetujuan 48 jam", keywords: "antrean sla tinjau review inbox",
        badge: "Navigasi", href: "/admin/review-queue",
      },
      {
        id: "cmd-admin-notif", title: "Buka Pusat Notifikasi Admin", subtitle: "Kelola kotak masuk & preferensi notifikasi", keywords: "notifikasi lonceng pesan inbox",
        badge: "Navigasi", href: "/admin/notifications",
      },
      {
        id: "cmd-admin-jp", title: "Buka Target & Kepatuhan JP ASN", subtitle: "Pantau capaian 20/24 JP per OPD & klaim eksternal", keywords: "jp jam pelajaran asn opd klaim",
        badge: "Navigasi", href: "/admin/jp",
      },
      {
        id: "cmd-admin-certs", title: "Buka Sertifikat & Verifikasi", subtitle: "Cek log sertifikat terbit & verifikasi resmi", keywords: "sertifikat verifikasi kode",
        badge: "Navigasi", href: "/admin/certificates",
      },
      {
        id: "cmd-admin-reports", title: "Buka Pusat Pelaporan Eksekutif", subtitle: "Laporan kepatuhan, kinerja editorial & ekspor", keywords: "laporan report eksekutif csv",
        badge: "Navigasi", href: "/admin/reports",
      },
      {
        id: "cmd-admin-schedules", title: "Buka Kalender Event & Jadwal", subtitle: "Atur jadwal tayang, agenda WIB & pin rekomendasi", keywords: "kalender event jadwal pin",
        badge: "Navigasi", href: "/admin/schedules",
      },
      {
        id: "cmd-new-knowledge", title: "+ Kelola & Buat Pengetahuan Baru", subtitle: "Buka modul Pusat Pengetahuan KMS", keywords: "buat pengetahuan kms sop artikel",
        badge: "Buat", href: "/admin/knowledge",
      },
      {
        id: "cmd-new-news", title: "+ Kelola & Buat Berita Baru", subtitle: "Buka modul Berita Editorial", keywords: "buat berita artikel editorial",
        badge: "Buat", href: "/admin/news",
      },
      {
        id: "cmd-new-training", title: "+ Kelola & Buat Pelatihan Penuh", subtitle: "Susun kursus Moodle & gelombang jadwal", keywords: "buat pelatihan kursus moodle",
        badge: "Buat", href: "/admin/training-programs",
      },
      {
        id: "cmd-new-path", title: "+ Kelola & Buat Jalur Belajar", subtitle: "Susun tahapan kompetensi bertingkat", keywords: "buat jalur belajar learning path",
        badge: "Buat", href: "/admin/learning-paths",
      }
    );
  } else {
    cmds.unshift(
      {
        id: "cmd-pub-events", title: "Buka Kalender & Event Pembelajaran", subtitle: "Jadwal gelombang pelatihan, webinar & pengumuman WIB", keywords: "kalender event jadwal agenda wib",
        badge: "Navigasi", href: "/events",
      },
      {
        id: "cmd-pub-jp", title: "Buka Target & Rekap JP ASN Saya", subtitle: "Pantau capaian 20/24 JP & ajukan klaim eksternal", keywords: "jp jam pelajaran asn target klaim",
        badge: "Navigasi", href: "/profile/jp",
      },
      {
        id: "cmd-pub-dash", title: "Buka Dasbor Pembelajar", subtitle: "Ringkasan progres belajar & rekomendasi", keywords: "dasbor dashboard belajar progres",
        badge: "Navigasi", href: "/dashboard",
      },
      {
        id: "cmd-pub-notif", title: "Buka Pusat Notifikasi", subtitle: "Pemberitahuan & pengaturan preferensi", keywords: "notifikasi pesan lonceng",
        badge: "Navigasi", href: "/notifications",
      },
      {
        id: "cmd-pub-catalog", title: "Jelajahi Katalog Pembelajaran", subtitle: "Pelatihan Penuh, Microlearning, Jalur Belajar & Webinar", keywords: "katalog pelatihan microlearning webinar",
        badge: "Navigasi", href: "/catalog",
      },
      {
        id: "cmd-pub-knowledge", title: "Buka Pusat Pengetahuan (KMS)", subtitle: "SOP, panduan kerja & Paspor Pengetahuan", keywords: "pengetahuan kms sop panduan",
        badge: "Navigasi", href: "/knowledge",
      }
    );
  }
  return cmds;
}

if (appearance) {
  for (const key of ["mode", "mood"]) {
    const option = [...appearance.querySelectorAll(`input[name="${key}"]`)].find((input) => input.value === root.dataset[key]);
    if (option) option.checked = true;
  }
  const compact = appearance.querySelector('[name="compact"]');
  if (compact) compact.checked = root.dataset.compact === "true";
  appearance.addEventListener("change", (event) => {
    const {name, value, checked} = event.target;
    if (!["mode", "mood", "compact"].includes(name)) return;
    applyAppearance(name === "compact" ? {compact: checked} : {[name]: value}, false);
  });
}

const gallery = document.querySelector("[data-gallery]");
if (gallery) {
  const controls = document.querySelector("[data-gallery-controls]");
  if (controls) {
    const setLayout = (layout) => {
      if (!["cards", "bento", "list"].includes(layout)) return;
      gallery.dataset.gallery = layout;
      for (const button of controls.querySelectorAll("[data-layout]")) {
        button.setAttribute("aria-pressed", String(button.dataset.layout === layout));
      }
    };
    try { setLayout(localStorage.getItem("tb-native-gallery-layout")); } catch {}
    controls.addEventListener("click", (event) => {
      const button = event.target.closest("[data-layout]");
      if (!button) return;
      setLayout(button.dataset.layout);
      try { localStorage.setItem("tb-native-gallery-layout", button.dataset.layout); } catch {}
      toast(`Tampilan galeri: ${button.textContent.trim()}.`);
    });
  }
  const kindFilter = document.querySelector("[data-gallery-filter]");
  if (kindFilter) {
    const cards = [...gallery.querySelectorAll(".media-card")];
    const empty = document.querySelector("[data-gallery-empty]");
    kindFilter.addEventListener("click", (event) => {
      const btn = event.target.closest("[data-kind-filter]");
      if (!btn) return;
      const chosen = btn.dataset.kindFilter || "";
      let shown = 0;
      for (const card of cards) {
        const match = !chosen || card.dataset.kind === chosen;
        card.hidden = !match;
        if (match) shown += 1;
      }
      if (empty) empty.hidden = shown > 0;
      for (const item of kindFilter.querySelectorAll("[data-kind-filter]")) {
        item.setAttribute("aria-pressed", String(item === btn));
      }
    });
  }
}

const catalogControls = document.querySelector("[data-catalog-controls]");
const catalogGrid = document.querySelector("[data-catalog-grid]");
if (catalogControls && catalogGrid) {
  const applyCatalogLayout = (layout) => {
    if (!["grid", "list"].includes(layout)) return;
    catalogGrid.dataset.catalogGrid = layout;
    for (const btn of catalogControls.querySelectorAll("[data-catalog-layout]")) {
      btn.setAttribute("aria-pressed", String(btn.dataset.catalogLayout === layout));
    }
  };
  try { applyCatalogLayout(localStorage.getItem("tb-native-catalog-layout")); } catch {}
  catalogControls.addEventListener("click", (event) => {
    const btn = event.target.closest("[data-catalog-layout]");
    if (!btn) return;
    applyCatalogLayout(btn.dataset.catalogLayout);
    try { localStorage.setItem("tb-native-catalog-layout", btn.dataset.catalogLayout); } catch {}
  });
}

const toc = document.querySelector("[data-toc]");
if (toc && "IntersectionObserver" in window) {
  const links = [...toc.querySelectorAll("a[href^='#']")];
  const targets = links.map((link) => document.getElementById(link.hash.slice(1))).filter(Boolean);
  if (targets.length) {
    const mark = (id) => {
      for (const link of links) link.toggleAttribute("data-toc-active", link.hash === "#" + id);
    };
    mark(targets[0].id);
    const observer = new IntersectionObserver((entries) => {
      const hit = entries.find((entry) => entry.isIntersecting);
      if (hit) mark(hit.target.id);
    }, {rootMargin: "-18% 0px -65% 0px", threshold: 0});
    for (const target of targets) observer.observe(target);
  }
}

const feedControls = document.querySelector("[data-feed-controls]");
const feed = document.querySelector("[data-feed]");
if (feedControls && feed) {
  const applyFeedLayout = (layout) => {
    if (!["magazine", "grid", "list"].includes(layout)) return;
    feed.dataset.feed = layout;
    for (const button of feedControls.querySelectorAll("[data-feed-layout]")) {
      button.setAttribute("aria-pressed", String(button.dataset.feedLayout === layout));
    }
  };
  try { applyFeedLayout(localStorage.getItem("tb-native-feed-layout")); } catch {}
  feedControls.addEventListener("click", (event) => {
    const button = event.target.closest("[data-feed-layout]");
    if (!button) return;
    const chosen = button.dataset.feedLayout;
    applyFeedLayout(chosen);
    try { localStorage.setItem("tb-native-feed-layout", chosen); } catch {}
    toast(`Konfigurasi tampilan: ${button.textContent.trim()}.`);
  });
}

for (const group of document.querySelectorAll(".disclosures")) {
  group.addEventListener("toggle", (event) => {
    if (!event.target.open || event.target.tagName !== "DETAILS") return;
    for (const item of group.querySelectorAll("details[open]")) {
      if (item !== event.target) item.open = false;
    }
  }, true);
}

const chart = document.querySelector("[data-chart]");
chart?.addEventListener("click", (event) => {
  const active = event.target.closest(".trend-point");
  if (!active) return;
  for (const button of chart.querySelectorAll(".trend-point")) {
    button.setAttribute("aria-pressed", String(button === active));
  }
  document.querySelector("[data-chart-output]").textContent = `${active.dataset.label}: ${active.dataset.count} aktivitas editorial.`;
});

function enhanceResponsiveTables() {
  for (const bare of document.querySelectorAll(".prose table")) {
    if (!bare.closest(".table-scroll")) {
      const wrap = document.createElement("div");
      wrap.className = "table-scroll";
      wrap.tabIndex = 0;
      wrap.setAttribute("role", "region");
      wrap.setAttribute("aria-label", "Tabel konten");
      bare.before(wrap);
      wrap.append(bare);
    }
  }
  for (const table of document.querySelectorAll(".table-scroll table")) {
    const headRow = table.tHead?.rows?.[0];
    const body = table.tBodies?.[0];
    if (!headRow || !body) continue;
    const headers = [...headRow.cells].map((th) => ({
      text: th.textContent.replace(/[↕↑↓]/g, "").trim(),
      isCheck: th.classList.contains("check-cell"),
      isActions: th.dataset.noExport !== undefined || /^(aksi|pengelolaan)/i.test(th.textContent.trim()),
    }));
    table.classList.add("is-responsive");
    for (const row of body.rows) {
      if (row.cells.length <= 1) continue;
      [...row.cells].forEach((cell, idx) => {
        const meta = headers[idx];
        if (!meta) return;
        if (meta.isCheck) {
          cell.dataset.cell = "check";
        } else if (meta.isActions) {
          cell.dataset.cell = "actions";
          cell.dataset.label = meta.text || "Pengelolaan";
        } else if (cell.tagName === "TH") {
          cell.dataset.cell = "primary";
          if (meta.text) cell.dataset.label = meta.text;
        } else if (meta.text) {
          cell.dataset.label = meta.text;
        }
      });
    }
  }
}
enhanceResponsiveTables();

function initPublicGlobalSearch() {
  const modal = document.getElementById("public-global-search");
  if (!modal) return;
  const input = modal.querySelector("[data-pgsearch-input]");
  const tabs = [...modal.querySelectorAll("[data-pgsearch-tab]")];
  const results = modal.querySelector("[data-pgsearch-results]");
  const fullLink = modal.querySelector("[data-pgsearch-full-link]");
  let activeTab = "all";
  let activeIdx = -1;
  let timer;
  let ctrl;

  const syncBodyLock = () => {
    document.body.classList.toggle("modal-open", Boolean(document.querySelector("dialog[open]")));
  };
  modal.addEventListener("close", syncBodyLock);
  for (const btn of modal.querySelectorAll("[data-modal-close]")) {
    btn.addEventListener("click", () => modal.close());
  }

  const updateActiveHit = () => {
    const items = [...results.querySelectorAll(".gsearch-hit")];
    items.forEach((el, idx) => {
      el.classList.toggle("is-active", idx === activeIdx);
      if (idx === activeIdx) el.scrollIntoView({block: "nearest"});
    });
  };

  const runSearch = async () => {
    ctrl?.abort();
    ctrl = new AbortController();
    const raw = input.value.trim();
    const isCmdPrefix = raw.startsWith(">");
    const cmdQ = (isCmdPrefix ? raw.slice(1) : raw).trim().toLocaleLowerCase("id");
    if (fullLink) fullLink.href = raw && !isCmdPrefix ? `/search?q=${encodeURIComponent(raw)}` : "/search";

    const allCmds = getQuickCommands({isAdmin: false});
    const matchedCmds = allCmds.filter((c) => {
      if (!cmdQ) return isCmdPrefix || activeTab === "commands";
      return `${c.title} ${c.subtitle} ${c.keywords}`.toLocaleLowerCase("id").includes(cmdQ);
    });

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
        syncBodyLock();
        if (cmd.run) cmd.run();
        else if (cmd.href) window.location.assign(cmd.href);
      });
      return btn;
    };

    if (isCmdPrefix || activeTab === "commands") {
      activeIdx = -1;
      if (!matchedCmds.length) {
        const p = document.createElement("p");
        p.className = "empty";
        p.textContent = "Aksi cepat tidak ditemukan. Coba ketik > gelap, > terang, > senja, atau > cetak.";
        results.replaceChildren(p);
        return;
      }
      const frag = document.createDocumentFragment();
      for (const cmd of matchedCmds) frag.append(buildCmdNode(cmd));
      results.replaceChildren(frag);
      return;
    }

    try {
      const resp = await fetch(`/api/public/global-search?${new URLSearchParams({q: raw, tab: activeTab})}`, {signal: ctrl.signal});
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
      activeTab = tab.dataset.pgsearchTab || "all";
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
      syncBodyLock();
    }
    input?.focus();
    runSearch();
  };
  for (const trigger of document.querySelectorAll("[data-open-public-gsearch]")) {
    trigger.addEventListener("click", openPalette);
  }
  document.addEventListener("keydown", (event) => {
    if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "k") {
      event.preventDefault();
      openPalette();
    }
  });
}
initPublicGlobalSearch();

function initNotificationBell() {
  const menu = document.querySelector("[data-notif-menu]");
  if (!menu) return;
  const audience = menu.dataset.notifAudience || "portal";
  const csrf = menu.dataset.csrf || "";
  const badge = menu.querySelector("[data-notif-badge]");
  const unreadPill = menu.querySelector("[data-notif-unread-pill]");
  const readAllBtn = menu.querySelector("[data-notif-read-all]");
  const list = menu.querySelector("[data-notif-list]");
  let loading = false;

  const syncUnreadUI = (count) => {
    const n = Math.max(0, Number(count) || 0);
    if (badge) {
      badge.textContent = n > 99 ? "99+" : String(n);
      badge.hidden = n === 0;
    }
    if (unreadPill) {
      unreadPill.textContent = `${n} baru`;
      unreadPill.hidden = n === 0;
    }
    if (readAllBtn) readAllBtn.hidden = n === 0;
  };

  const renderState = (msg) => {
    if (!list) return;
    const p = document.createElement("p");
    p.className = "notif-panel-state";
    p.textContent = msg;
    list.replaceChildren(p);
  };

  const loadPreview = async () => {
    if (loading || !list) return;
    loading = true;
    renderState("Memuat notifikasi terbaru…");
    try {
      const resp = await fetch(`/api/notifications/preview?audience=${encodeURIComponent(audience)}`, {
        headers: {Accept: "application/json"},
      });
      if (!resp.ok) {
        renderState("Notifikasi belum dapat dimuat saat ini.");
        return;
      }
      const data = await resp.json();
      syncUnreadUI(data.unread_count);
      const items = Array.isArray(data.items) ? data.items : [];
      if (!items.length) {
        renderState("Belum ada notifikasi baru. Semua aman terkendali.");
        return;
      }
      const frag = document.createDocumentFragment();
      for (const it of items) {
        const row = document.createElement("a");
        row.className = `notif-item${it.is_unread ? " is-unread" : ""}`;
        row.href = it.target_url || (audience === "admin" ? "/admin/notifications" : "/notifications");
        row.dataset.notifId = it.id || "";
        row.dataset.notifUnread = it.is_unread ? "1" : "0";

        const dot = document.createElement("span");
        dot.className = "notif-item-dot";
        dot.setAttribute("aria-hidden", "true");

        const content = document.createElement("div");
        content.className = "notif-item-copy";

        const meta = document.createElement("div");
        meta.className = "notif-item-meta";
        const tag = document.createElement("span");
        tag.className = "notif-item-tag";
        tag.textContent = it.event_label || "Pemberitahuan";
        meta.append(tag);
        if (it.time_label) {
          const tm = document.createElement("small");
          tm.textContent = it.time_label;
          meta.append(tm);
        }

        const title = document.createElement("strong");
        title.className = "notif-item-title";
        title.textContent = it.title || "Notifikasi";

        content.append(meta, title);
        if (it.body) {
          const body = document.createElement("p");
          body.className = "notif-item-body";
          body.textContent = it.body;
          content.append(body);
        }

        row.append(dot, content);
        row.addEventListener("click", () => {
          if (row.dataset.notifUnread === "1" && row.dataset.notifId) {
            const body = new URLSearchParams({csrf_token: csrf, audience});
            fetch(`/api/notifications/${encodeURIComponent(row.dataset.notifId)}/read`, {
              method: "POST",
              headers: {"Content-Type": "application/x-www-form-urlencoded"},
              body,
              keepalive: true,
            }).catch(() => {});
          }
        });
        frag.append(row);
      }
      list.replaceChildren(frag);
    } catch {
      renderState("Gagal terhubung ke layanan notifikasi.");
    } finally {
      loading = false;
    }
  };

  menu.addEventListener("toggle", () => {
    if (menu.open) loadPreview();
  });

  readAllBtn?.addEventListener("click", async () => {
    readAllBtn.disabled = true;
    try {
      const body = new URLSearchParams({csrf_token: csrf, audience});
      const resp = await fetch("/api/notifications/read-all", {
        method: "POST",
        headers: {"Content-Type": "application/x-www-form-urlencoded"},
        body,
      });
      if (!resp.ok) {
        toast("Gagal menandai semua notifikasi.");
        return;
      }
      syncUnreadUI(0);
      for (const row of menu.querySelectorAll(".notif-item.is-unread")) {
        row.classList.remove("is-unread");
        row.dataset.notifUnread = "0";
      }
      toast("Seluruh notifikasi ditandai sudah dibaca.");
    } catch {
      toast("Koneksi gagal saat menandai notifikasi.");
    } finally {
      readAllBtn.disabled = false;
    }
  });
}
initNotificationBell();

function initReadingProgress() {
  const track = document.querySelector("[data-reading-progress]");
  const bar = track?.querySelector(".reading-progress-bar");
  if (!track || !bar) return;
  let raf = 0;
  const update = () => {
    raf = 0;
    const max = Math.max(1, document.documentElement.scrollHeight - window.innerHeight);
    const pct = Math.min(1, Math.max(0, window.scrollY / max));
    bar.style.transform = `scaleX(${pct.toFixed(4)})`;
  };
  update();
  window.addEventListener("scroll", () => { if (!raf) raf = requestAnimationFrame(update); }, {passive: true});
  window.addEventListener("resize", () => { if (!raf) raf = requestAnimationFrame(update); }, {passive: true});
}
initReadingProgress();

function initQuickPageActions() {
  document.addEventListener("click", (event) => {
    const printBtn = event.target.closest("[data-print-page]");
    if (printBtn) {
      window.print();
      return;
    }
    const copyUrlBtn = event.target.closest("[data-copy-url]");
    if (copyUrlBtn) {
      navigator.clipboard?.writeText(window.location.href)
        .then(() => toast("Tautan halaman disalin ke papan klip."))
        .catch(() => toast("Gagal menyalin tautan."));
      return;
    }
    if (!document.body.classList.contains("admin")) {
      const copyBtn = event.target.closest("[data-copy]");
      if (copyBtn) {
        const val = copyBtn.getAttribute("data-copy") || "";
        if (val) {
          navigator.clipboard?.writeText(val)
            .then(() => toast("Berhasil disalin ke papan klip."))
            .catch(() => toast("Gagal menyalin teks."));
        }
      }
    }
  });
}
initQuickPageActions();

function initGalleryLightbox() {
  const galleryHost = document.querySelector("[data-lightbox-gallery]");
  const dialog = document.getElementById("gallery-lightbox");
  if (!galleryHost || !(dialog instanceof HTMLDialogElement)) return;
  const cards = [...galleryHost.querySelectorAll("[data-lb-item]")];
  if (!cards.length) return;
  const img = dialog.querySelector("[data-lb-img]");
  const video = dialog.querySelector("[data-lb-video]");
  const titleEl = dialog.querySelector("[data-lb-title-el]");
  const kindEl = dialog.querySelector("[data-lb-kind-pill]");
  const counterEl = dialog.querySelector("[data-lb-counter]");
  const transcriptEl = dialog.querySelector("[data-lb-transcript-el]");
  const prevBtn = dialog.querySelector("[data-lb-prev]");
  const nextBtn = dialog.querySelector("[data-lb-next]");
  let idx = 0;

  const stopVideo = () => {
    if (video) {
      video.pause();
      video.removeAttribute("src");
      video.load();
    }
  };

  const showAt = (nextIdx) => {
    idx = (nextIdx + cards.length) % cards.length;
    const c = cards[idx];
    const isVideo = c.dataset.lbVideo === "true" && Boolean(c.dataset.lbSrc);
    stopVideo();
    if (isVideo && video) {
      if (img) img.hidden = true;
      video.hidden = false;
      video.poster = c.dataset.lbFallback || "";
      video.src = c.dataset.lbSrc || "";
    } else {
      if (video) video.hidden = true;
      if (img) {
        img.hidden = false;
        img.onerror = () => {
          if (c.dataset.lbFallback && img.src !== c.dataset.lbFallback) {
            img.onerror = null;
            img.src = c.dataset.lbFallback;
          }
        };
        img.src = c.dataset.lbSrc || c.dataset.lbFallback || "";
        img.alt = c.dataset.lbAlt || c.dataset.lbTitle || "";
      }
    }
    if (titleEl) titleEl.textContent = c.dataset.lbTitle || "";
    if (kindEl) kindEl.textContent = c.dataset.lbKind || "Media";
    if (counterEl) counterEl.textContent = `${idx + 1} / ${cards.length}`;
    if (transcriptEl) {
      const tr = (c.dataset.lbTranscript || "").trim();
      transcriptEl.textContent = tr;
      transcriptEl.hidden = !tr;
    }
    if (prevBtn) prevBtn.hidden = cards.length <= 1;
    if (nextBtn) nextBtn.hidden = cards.length <= 1;
  };

  galleryHost.addEventListener("click", (event) => {
    const opener = event.target.closest("[data-lightbox-open]");
    if (!opener) return;
    const i = Number(opener.dataset.lightboxOpen) || 0;
    showAt(i);
    if (!dialog.open) dialog.showModal();
  });
  prevBtn?.addEventListener("click", () => showAt(idx - 1));
  nextBtn?.addEventListener("click", () => showAt(idx + 1));
  dialog.addEventListener("close", stopVideo);
  dialog.addEventListener("keydown", (event) => {
    if (event.key === "ArrowLeft") { event.preventDefault(); showAt(idx - 1); }
    else if (event.key === "ArrowRight") { event.preventDefault(); showAt(idx + 1); }
  });
}
initGalleryLightbox();

function initShortcutsModal() {
  const modal = document.getElementById("shortcuts-modal");
  if (!(modal instanceof HTMLDialogElement)) return;
  document.addEventListener("keydown", (event) => {
    if (event.key !== "?" || event.ctrlKey || event.metaKey || event.altKey) return;
    const tag = (document.activeElement?.tagName || "").toUpperCase();
    if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || document.activeElement?.isContentEditable) return;
    event.preventDefault();
    if (modal.open) modal.close();
    else modal.showModal();
  });
}
initShortcutsModal();

function initNotificationCenter() {
  for (const host of document.querySelectorAll("[data-notif-view-group]")) {
    const buttons = [...host.querySelectorAll("[data-notif-view]")];
    const panes = [...host.querySelectorAll("[data-notif-pane]")];
    const quickBar = host.querySelector("[data-notif-quick-bar]");
    const quickEmpty = host.querySelector("[data-notif-quick-empty]");
    const filterBtns = [...host.querySelectorAll("[data-notif-filter]")];
    const searchInput = host.querySelector("[data-notif-quick-search]");
    if (!buttons.length || !panes.length) continue;

    const scope = host.dataset.notifScope || "portal";
    const storageKey = `tb-notif-view:${scope}`;
    let activeMode = "table";
    let statusFilter = "all";

    const applyQuickFilter = () => {
      const pane = panes.find((p) => p.dataset.notifPane === activeMode);
      if (!pane || activeMode === "table") {
        if (quickEmpty) quickEmpty.hidden = true;
        return;
      }
      const q = (searchInput?.value || "").trim().toLocaleLowerCase("id");
      let shown = 0;
      for (const entry of pane.querySelectorAll("[data-notif-entry]")) {
        const stOk = statusFilter === "all" || entry.dataset.status === statusFilter;
        const txtOk = !q || (entry.textContent || "").toLocaleLowerCase("id").includes(q);
        const match = stOk && txtOk;
        entry.hidden = !match;
        if (match) shown += 1;
      }
      if (quickEmpty) quickEmpty.hidden = shown > 0;
    };

    const applyMode = (mode, announce = false) => {
      activeMode = ["table", "list", "cards"].includes(mode) ? mode : "table";
      for (const b of buttons) b.setAttribute("aria-pressed", String(b.dataset.notifView === activeMode));
      for (const p of panes) p.hidden = p.dataset.notifPane !== activeMode;
      if (quickBar) quickBar.hidden = activeMode === "table";
      applyQuickFilter();
      try { localStorage.setItem(storageKey, activeMode); } catch {}
      if (announce) {
        const labels = {table: "Tabel (DataTable)", list: "Daftar Ringkas", cards: "Kartu"};
        toast(`Tampilan notifikasi: ${labels[activeMode] || activeMode}.`);
      }
    };

    let saved = "table";
    try { saved = localStorage.getItem(storageKey) || "table"; } catch {}
    applyMode(saved, false);

    for (const btn of buttons) {
      btn.addEventListener("click", () => applyMode(btn.dataset.notifView, true));
    }
    for (const fb of filterBtns) {
      fb.addEventListener("click", () => {
        statusFilter = fb.dataset.notifFilter || "all";
        for (const x of filterBtns) x.setAttribute("aria-pressed", String(x === fb));
        applyQuickFilter();
      });
    }
    searchInput?.addEventListener("input", applyQuickFilter);
  }
}
initNotificationCenter();

if (document.querySelector("[data-table]")) {
  import("./table.mjs").then(({enhanceTable}) => {
    for (const table of document.querySelectorAll("[data-table]")) enhanceTable(table, toast);
  });
}
if (document.querySelector("[data-editor]")) {
  import("./editor.mjs").then(({enhanceEditor}) => enhanceEditor(document.querySelector("[data-editor]"), toast));
}
if (document.querySelector("[data-suggest]")) {
  import("./choices.mjs").then(({enhanceSearch}) => {
    for (const form of document.querySelectorAll("[data-suggest]")) enhanceSearch(form);
  });
}
if (document.body.classList.contains("admin") && !document.body.classList.contains("admin-landing")) {
  import("./admin_studio.mjs").then(({initAdminStudio}) => initAdminStudio());
}
if ("serviceWorker" in navigator) {
  window.addEventListener("load", () => {
    navigator.serviceWorker.register("/sw.js").catch(() => {});
  });
}

function initTelemetry() {
  if (document.body.classList.contains("admin")) return;
  if (navigator.doNotTrack === "1") return;
  const path = window.location.pathname || "/";
  if (path.startsWith("/admin") || path.startsWith("/auth") || path.startsWith("/api/")) return;

  const referrer = document.referrer || "";
  const sendEvent = (payload) => {
    try {
      const serialized = JSON.stringify(payload);
      if (navigator.sendBeacon) {
        const blob = new Blob([serialized], {type: "application/json"});
        if (navigator.sendBeacon("/api/telemetry/event", blob)) return;
      }
      fetch("/api/telemetry/event", {
        method: "POST",
        headers: {"Content-Type": "application/json"},
        body: serialized,
        keepalive: true,
        credentials: "same-origin",
      }).catch(() => {});
    } catch {}
  };

  sendEvent({
    event_type: "portal.page_view",
    url: path,
    referrer,
    metadata: {route: path},
  });

  const detailRoutes = [
    ["/knowledge/", "knowledge"],
    ["/news/", "news"],
    ["/announcements/", "announcement"],
    ["/training-programs/", "training_program"],
    ["/microlearning/", "microlearning"],
    ["/learning-paths/", "learning_path"],
    ["/webinars/", "webinar"],
    ["/media-gallery/", "media_collection"],
  ];
  for (const [prefix, contentType] of detailRoutes) {
    if (path.startsWith(prefix)) {
      const rest = path.slice(prefix.length).replace(/\/+$/, "");
      if (rest && !rest.includes("/")) {
        sendEvent({
          event_type: "content.viewed",
          url: path,
          referrer,
          metadata: {content_type: contentType, target_id: rest},
        });
      }
      break;
    }
  }
}
initTelemetry();

if (document.getElementById("ai-assistant-modal")) {
  import("./assistant.mjs?v=20261128f")
    .then((m) => m.initAssistantModal(toast))
    .catch(() => {});
}

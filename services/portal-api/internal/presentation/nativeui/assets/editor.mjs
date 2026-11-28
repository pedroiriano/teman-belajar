import {enhanceCombo} from "./choices.mjs";

const draftKey = "tb-native-preview:article:v1";
const maxAge = 7 * 86400000;
const markers = {
  heading: ["## ", "", "Judul bagian"], bold: ["**", "**", "teks tebal"],
  italic: ["*", "*", "teks miring"], list: ["- ", "", "Butir daftar"], quote: ["> ", "", "Kutipan"],
};

function inline(element, value) {
  const tokens = /\*\*([^*]+)\*\*|\*([^*]+)\*/g;
  let cursor = 0;
  for (const token of value.matchAll(tokens)) {
    element.append(value.slice(cursor, token.index));
    const node = document.createElement(token[1] ? "strong" : "em");
    node.textContent = token[1] || token[2];
    element.append(node);
    cursor = token.index + token[0].length;
  }
  element.append(value.slice(cursor));
}

function buildPreview(host, title, source) {
  const heading = document.createElement("h2");
  heading.textContent = title.trim() || "Judul artikel";
  host.replaceChildren(heading);
  let list = null;
  for (const raw of source.split("\n")) {
    const line = raw.trim();
    if (!line) { list = null; continue; }
    if (line.startsWith("- ")) {
      if (!list) {
        list = document.createElement("ul");
        host.append(list);
      }
      const item = document.createElement("li");
      inline(item, line.slice(2));
      list.append(item);
      continue;
    }
    list = null;
    const headingLine = line.startsWith("## ");
    const quoteLine = line.startsWith("> ");
    const element = document.createElement(headingLine ? "h3" : quoteLine ? "blockquote" : "p");
    inline(element, headingLine ? line.slice(3) : quoteLine ? line.slice(2) : line);
    host.append(element);
  }
}

export function enhanceEditor(form, toast) {
  const title = form.elements.title;
  const body = form.elements.body;
  const category = form.elements.category;
  const combo = enhanceCombo(category);
  const tools = form.querySelector("[data-editor-tools]");
  const discard = form.querySelector("[data-reset-draft]");
  const status = form.querySelector("[data-draft-status]");
  const errors = form.querySelector("[data-errors]");
  const button = form.querySelector('[type="submit"]');
  const fields = new Map([["title", title], ["body", body], ["category", combo.input]]);
  let saving = false;
  tools.hidden = false;
  discard.hidden = false;

  const countWords = () => {
    const text = body.value.trim();
    form.querySelector("[data-word-count]").textContent = `${text ? text.split(/\s+/u).length : 0} kata`;
  };
  try {
    const draft = JSON.parse(localStorage.getItem(draftKey) || "null");
    if (draft && Date.now() - draft.updated < maxAge) {
      title.value = typeof draft.title === "string" ? draft.title.slice(0, 120) : "";
      body.value = typeof draft.body === "string" ? draft.body.slice(0, 10000) : "";
      category.value = typeof draft.category === "string" ? draft.category : "";
      combo.sync();
      status.textContent = "Draf dari perangkat ini dipulihkan.";
    } else if (draft) {
      localStorage.removeItem(draftKey);
    }
  } catch {
    status.textContent = "Penyimpanan draf browser tidak tersedia.";
  }
  countWords();

  const save = () => {
    countWords();
    try {
      if (!title.value && !body.value && !category.value) localStorage.removeItem(draftKey);
      else localStorage.setItem(draftKey, JSON.stringify({
        title: title.value, body: body.value, category: category.value, updated: Date.now(),
      }));
      if (status.textContent !== "Draf tersimpan di perangkat ini.") status.textContent = "Draf tersimpan di perangkat ini.";
      return true;
    } catch {
      status.textContent = "Draf gagal tersimpan. Salin isian sebelum menutup halaman.";
      return false;
    }
  };
  form.addEventListener("input", (event) => {
    if (event.target.type === "file") return;
    save();
  });
  category.addEventListener("change", save);
  tools.addEventListener("click", (event) => {
    const mark = event.target.closest("[data-mark]");
    if (mark) {
      const [left, right, example] = markers[mark.dataset.mark];
      const start = body.selectionStart;
      const end = body.selectionEnd;
      const chosen = body.value.slice(start, end) || example;
      let prefix = left;
      if (right === "" && start > 0 && body.value[start - 1] !== "\n") prefix = "\n" + prefix;
      if (body.value.length - (end - start) + prefix.length + chosen.length + right.length > body.maxLength) return;
      body.setRangeText(prefix + chosen + right, start, end, "end");
      body.focus();
      body.setSelectionRange(start + prefix.length, start + prefix.length + chosen.length);
      save();
    }
    if (event.target.closest("[data-preview-article]")) {
      buildPreview(document.querySelector("[data-editor-preview]"), title.value, body.value);
    }
  });

  const replaceErrors = (next) => {
    for (const [name, field] of fields) {
      const message = next?.[name] || "";
      form.querySelector(`[data-field-error="${name}"]`).textContent = message;
      field.setAttribute("aria-invalid", String(Boolean(message)));
    }
    if (!next) errors.hidden = true;
  };
  const showError = (message) => {
    errors.textContent = message;
    errors.hidden = false;
    errors.focus();
  };
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (saving) return;
    replaceErrors();
    const saved = save();
    saving = true;
    button.disabled = true;
    button.textContent = "Memeriksa…";
    try {
      const response = await fetch(form.action, {
        method: "POST", headers: {Accept: "application/json"},
        body: new URLSearchParams(new FormData(form)), signal: AbortSignal.timeout(6000),
      });
      const validation = await response.json();
      if (!response.ok) {
        replaceErrors(validation.fields);
        showError(validation.message || "Periksa isian yang ditandai.");
        return;
      }
      toast(saved ? "Isian valid dan draf sudah tersimpan." : "Isian valid. Penyimpanan draf belum tersedia.");
    } catch {
      showError(saved ? "Koneksi belum tersedia. Draf sudah tersimpan di perangkat ini." :
        "Koneksi dan penyimpanan draf belum tersedia. Salin isian Anda terlebih dahulu.");
    } finally {
      saving = false;
      button.disabled = false;
      button.textContent = "Periksa isian";
    }
  });
  document.querySelector("[data-confirm-reset]").addEventListener("click", (event) => {
    form.reset();
    combo.sync();
    replaceErrors();
    save();
    files([]);
    event.target.closest("dialog").close();
    status.textContent = "Draf dihapus.";
    toast("Draf dihapus.");
  });

  const zone = form.querySelector("[data-dropzone]");
  const input = zone.querySelector("input[type=file]");
  const list = zone.querySelector("[data-file-list]");
  const imageTypes = new Set(["image/jpeg", "image/png", "image/webp", "image/gif"]);
  const imageURLs = new Set();
  function releaseImages() {
    for (const url of imageURLs) URL.revokeObjectURL(url);
    imageURLs.clear();
  }
  function files(collection) {
    releaseImages();
    const chosen = [...collection];
    const maxVisible = 20;
    const items = chosen.slice(0, maxVisible).map((file, index) => {
      const item = document.createElement("li");
      item.textContent = `${file.name} · ${Math.ceil(file.size / 1024)} KB`;
      if (index < 6 && imageTypes.has(file.type) && file.size <= 8 * 1024 * 1024) {
        const image = document.createElement("img");
        const source = URL.createObjectURL(file);
        imageURLs.add(source);
        image.src = source;
        image.alt = "";
        image.width = 96;
        image.height = 60;
        image.decoding = "async";
        image.addEventListener("error", () => image.remove(), {once: true});
        item.prepend(image);
      }
      return item;
    });
    if (chosen.length > maxVisible) {
      const rest = document.createElement("li");
      rest.textContent = `${chosen.length - maxVisible} berkas lainnya`;
      items.push(rest);
    }
    list.replaceChildren(...items);
  }
  window.addEventListener("pagehide", (event) => { if (!event.persisted) releaseImages(); });
  input.addEventListener("change", () => {
    files(input.files);
    if (input.files.length) toast(`${input.files.length} berkas dipilih untuk pratinjau.`);
  });
  zone.addEventListener("dragover", (event) => { event.preventDefault(); zone.dataset.dragging = ""; });
  zone.addEventListener("dragleave", (event) => {
    if (!zone.contains(event.relatedTarget)) delete zone.dataset.dragging;
  });
  zone.addEventListener("drop", (event) => {
    event.preventDefault();
    delete zone.dataset.dragging;
    if (!event.dataTransfer?.files.length) return;
    input.files = event.dataTransfer.files;
    input.dispatchEvent(new Event("change"));
  });
}

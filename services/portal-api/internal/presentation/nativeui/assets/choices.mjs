function setupList(input, selectItem) {
  const panel = document.createElement("ul");
  panel.id = input.id + "-options";
  panel.className = input.type === "search" ? "suggestions" : "combo-options";
  panel.setAttribute("role", "listbox");
  panel.hidden = true;
  input.after(panel);
  input.setAttribute("role", "combobox");
  input.setAttribute("aria-controls", panel.id);
  input.setAttribute("aria-autocomplete", "list");
  input.setAttribute("aria-expanded", "false");
  let data = [];
  let active = -1;

  const close = () => {
    panel.hidden = true;
    active = -1;
    input.setAttribute("aria-expanded", "false");
    input.removeAttribute("aria-activedescendant");
  };
  const show = (items) => {
    data = items;
    active = -1;
    input.removeAttribute("aria-activedescendant");
    panel.replaceChildren(...items.map((entry, index) => {
      const node = document.createElement("li");
      node.id = panel.id + "-" + index;
      node.dataset.index = String(index);
      node.setAttribute("role", "option");
      node.setAttribute("aria-selected", "false");
      node.textContent = entry.label;
      if (entry.detail) {
        const detail = document.createElement("small");
        detail.textContent = entry.detail;
        node.append(detail);
      }
      return node;
    }));
    panel.hidden = !items.length;
    input.setAttribute("aria-expanded", String(items.length > 0));
  };
  const choose = (index) => {
    const entry = data[index];
    if (!entry) return;
    close();
    selectItem(entry);
  };
  input.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && !panel.hidden) {
      event.preventDefault();
      event.stopPropagation();
      close();
    } else if (!panel.hidden && (event.key === "ArrowDown" || event.key === "ArrowUp")) {
      event.preventDefault();
      const step = event.key === "ArrowDown" ? 1 : -1;
      active = active < 0 && step < 0 ? data.length - 1 : (active + step + data.length) % data.length;
      for (const [index, child] of [...panel.children].entries()) child.setAttribute("aria-selected", String(index === active));
      const option = panel.children[active];
      input.setAttribute("aria-activedescendant", option.id);
      option.scrollIntoView({block: "nearest"});
    } else if (event.key === "Enter" && !panel.hidden && active >= 0) {
      event.preventDefault();
      choose(active);
    }
  });
  input.addEventListener("blur", close);
  panel.addEventListener("pointerdown", (event) => {
    if (event.target.closest("[data-index]")) event.preventDefault();
  });
  panel.addEventListener("click", (event) => {
    const option = event.target.closest("[data-index]");
    if (option) choose(Number(option.dataset.index));
  });
  return {close, show};
}

const labels = {
  news: "Berita", knowledge: "Pengetahuan", course: "Kursus Moodle",
  microlearning: "Pembelajaran singkat", announcement: "Pengumuman", faq: "FAQ",
};

export function enhanceSearch(form) {
  const input = form.querySelector("input[type=search]");
  const list = setupList(input, (entry) => { location.assign(entry.href); });
  let timer;
  let request;

  const suggest = () => {
    clearTimeout(timer);
    request?.abort();
    list.close();
    const keyword = input.value.trim();
    if (keyword.length < 2) return;
    timer = setTimeout(async () => {
      request = new AbortController();
      const signal = request.signal;
      try {
        const response = await fetch("/preview/suggestions?" + new URLSearchParams({q: keyword}), {signal});
        if (!response.ok) return;
        const items = await response.json();
        if (signal.aborted || document.activeElement !== input || input.value.trim() !== keyword) return;
        const options = items.filter((item) => item.title && item.url)
          .map((item) => ({label: item.title, detail: labels[item.content_type] || "Materi", href: item.url}));
        list.show(options);
      } catch {
        // The normal GET form stays usable when suggestions are unavailable.
      }
    }, 230);
  };
  input.addEventListener("input", suggest);
  input.addEventListener("focus", suggest);
  input.addEventListener("blur", () => {
    clearTimeout(timer);
    request?.abort();
  });
}

export function enhanceCombo(select) {
  if (select.dataset.select2Ready === "1") return null;
  select.dataset.select2Ready = "1";
  const wrapper = document.createElement("div");
  wrapper.className = "combo select2-box";
  const input = document.createElement("input");
  input.type = "text";
  const baseId = select.id || ("s2-" + Math.random().toString(36).slice(2, 8));
  select.id = baseId;
  input.id = baseId + "-combo";
  input.autocomplete = "off";
  input.placeholder = select.dataset.placeholder || "Cari atau pilih opsi…";
  input.required = select.required;
  const desc = select.getAttribute("aria-describedby");
  if (desc) input.setAttribute("aria-describedby", desc);
  const label = select.labels?.[0];
  const clear = document.createElement("button");
  clear.type = "button";
  clear.className = "button button-quiet select2-clear";
  clear.textContent = "×";
  clear.setAttribute("aria-label", "Kosongkan pilihan");
  wrapper.append(input, clear);
  select.after(wrapper);
  if (label && !label.contains(select)) label.htmlFor = input.id;
  select.hidden = true;
  select.required = false;
  const entries = [...select.options].filter(({disabled}) => !disabled).map(({value, text}) => ({value, label: text.trim()}));
  const sync = () => {
    const found = entries.find(({value}) => value === select.value);
    input.value = found && found.value !== "" ? found.label : "";
    input.setCustomValidity("");
    clear.hidden = !input.value;
  };
  const set = (value) => {
    select.value = value;
    sync();
    select.dispatchEvent(new Event("change", {bubbles: true}));
  };
  const list = setupList(input, (choice) => set(choice.value));
  const filter = () => {
    const text = input.value.trim().toLocaleLowerCase("id");
    const matched = entries.filter((entry) => !text || entry.label.toLocaleLowerCase("id").includes(text));
    list.show(matched.length ? matched : [{value: "", label: "Tidak ditemukan", detail: "Ubah kata kunci"}]);
  };
  input.addEventListener("focus", () => list.show(entries));
  input.addEventListener("input", () => {
    const trimmed = input.value.trim().toLocaleLowerCase("id");
    const exact = entries.find(({label}) => label.toLocaleLowerCase("id") === trimmed);
    select.value = exact ? exact.value : "";
    input.setCustomValidity(input.value && !exact ? "Pilih salah satu opsi yang tersedia." : "");
    clear.hidden = !input.value;
    filter();
  });
  input.addEventListener("keydown", (event) => {
    if (event.key === "ArrowDown" && input.getAttribute("aria-expanded") === "false") {
      event.preventDefault();
      list.show(entries);
    }
  });
  clear.addEventListener("click", () => { set(""); input.focus(); });
  select.addEventListener("change", sync);
  sync();
  return {input, sync};
}

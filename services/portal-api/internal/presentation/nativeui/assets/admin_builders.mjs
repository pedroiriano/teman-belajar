const KIND_LABELS = {
  course: "Kursus Moodle",
  knowledge: "Pengetahuan",
  microlearning: "Microlearning",
  webinar: "Webinar",
};

function el(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

function toDatetimeLocalWIB(iso) {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  const wib = new Date(d.getTime() + 7 * 3600 * 1000);
  return wib.toISOString().slice(0, 16);
}

/* ==========================================================================
   1. Learning Path Step Builder ([data-lp-builder])
   ========================================================================== */
let lpOptionsCache = null;
async function fetchLPOptions() {
  if (lpOptionsCache) return lpOptionsCache;
  try {
    const r = await fetch("/admin/api/learning-paths/options");
    if (!r.ok) return [];
    const j = await r.json();
    lpOptionsCache = Array.isArray(j.data) ? j.data : [];
    return lpOptionsCache;
  } catch {
    return [];
  }
}

function initLearningPathBuilder(host, toast) {
  const hidden = host.querySelector('input[name="items_json"]');
  const pickerList = host.querySelector("[data-lp-options]");
  const searchInput = host.querySelector("[data-lp-search]");
  const kindTabs = [...host.querySelectorAll("[data-lp-kind]")];
  const stepsHost = host.querySelector("[data-lp-steps]");
  const summaryPill = host.querySelector("[data-lp-summary]");
  if (!hidden || !pickerList || !stepsHost) return;

  let options = [];
  let activeKind = "";
  let items = [];

  const syncHidden = () => {
    // Re-key safely while keeping prerequisite references valid
    const validKeys = new Set(items.map((it) => it.key));
    for (const it of items) {
      it.prerequisite_keys = (it.prerequisite_keys || []).filter((k) => validKeys.has(k) && k !== it.key);
    }
    hidden.value = JSON.stringify(items);
    if (summaryPill) {
      const reqCnt = items.filter((i) => i.required).length;
      const msCnt = items.filter((i) => i.milestone).length;
      summaryPill.textContent = `${items.length} Tahap · ${reqCnt} Wajib · ${msCnt} Milestone`;
    }
  };

  const renderSteps = () => {
    syncHidden();
    stepsHost.replaceChildren();
    if (!items.length) {
      stepsHost.append(el("p", "empty", "Belum ada tahapan dipilih. Pilih Kursus Moodle, Pengetahuan, Microlearning, atau Webinar dari katalog sumber di atas."));
      return;
    }
    items.forEach((step, idx) => {
      const card = el("div", "builder-card");
      const head = el("div", "builder-card-head");
      const badgeGroup = el("div", "row-actions");
      badgeGroup.append(
        el("span", "status-pill", `Tahap ${String(idx + 1).padStart(2, "0")}`),
        el("span", "type-tag", KIND_LABELS[step.kind] || step.kind),
        el("code", "subtle", step.source_ref)
      );
      const ctrlGroup = el("div", "row-actions");
      const upBtn = el("button", "button button-quiet", "↑");
      upBtn.type = "button";
      upBtn.disabled = idx === 0;
      upBtn.setAttribute("aria-label", `Naikkan tahap ${idx + 1}`);
      upBtn.addEventListener("click", () => {
        [items[idx - 1], items[idx]] = [items[idx], items[idx - 1]];
        renderSteps();
      });
      const downBtn = el("button", "button button-quiet", "↓");
      downBtn.type = "button";
      downBtn.disabled = idx === items.length - 1;
      downBtn.setAttribute("aria-label", `Turunkan tahap ${idx + 1}`);
      downBtn.addEventListener("click", () => {
        [items[idx + 1], items[idx]] = [items[idx], items[idx + 1]];
        renderSteps();
      });
      const delBtn = el("button", "button button-quiet", "Hapus");
      delBtn.type = "button";
      delBtn.addEventListener("click", () => {
        items.splice(idx, 1);
        renderSteps();
        toast?.("Tahap dihapus dari jalur belajar.", "info");
      });
      ctrlGroup.append(upBtn, downBtn, delBtn);
      head.append(badgeGroup, ctrlGroup);

      const fields = el("div", "form-two-col");
      const lblWrap = el("label", "", "Label Tahap");
      const lblInp = el("input");
      lblInp.type = "text";
      lblInp.value = step.label || "";
      lblInp.addEventListener("input", () => { step.label = lblInp.value; syncHidden(); });
      lblWrap.append(lblInp);

      const sumWrap = el("label", "", "Ringkasan Tahap (opsional)");
      const sumInp = el("input");
      sumInp.type = "text";
      sumInp.value = step.summary || "";
      sumInp.placeholder = "Capaian kompetensi pada tahap ini";
      sumInp.addEventListener("input", () => { step.summary = sumInp.value; syncHidden(); });
      sumWrap.append(sumInp);
      fields.append(lblWrap, sumWrap);

      const flags = el("div", "builder-flags");
      const reqLbl = el("label", "builder-check");
      const reqCb = el("input");
      reqCb.type = "checkbox";
      reqCb.checked = Boolean(step.required);
      reqCb.addEventListener("change", () => { step.required = reqCb.checked; syncHidden(); });
      reqLbl.append(reqCb, el("span", "", "Wajib diselesaikan"));

      const msLbl = el("label", "builder-check");
      const msCb = el("input");
      msCb.type = "checkbox";
      msCb.checked = Boolean(step.milestone);
      msCb.addEventListener("change", () => { step.milestone = msCb.checked; syncHidden(); });
      msLbl.append(msCb, el("span", "", "Tonggak / Milestone"));
      flags.append(reqLbl, msLbl);

      card.append(head, fields, flags);

      // Prerequisites from preceding stages
      if (idx > 0) {
        const prereqBox = el("div", "builder-prereq");
        prereqBox.append(el("span", "subtle", "Prasyarat (terbuka setelah menyelesaikan):"));
        const prereqChips = el("div", "builder-flags");
        for (let p = 0; p < idx; p++) {
          const prev = items[p];
          const pLbl = el("label", "builder-check");
          const pCb = el("input");
          pCb.type = "checkbox";
          pCb.checked = (step.prerequisite_keys || []).includes(prev.key);
          pCb.addEventListener("change", () => {
            const set = new Set(step.prerequisite_keys || []);
            if (pCb.checked) set.add(prev.key);
            else set.delete(prev.key);
            step.prerequisite_keys = [...set];
            syncHidden();
          });
          pLbl.append(pCb, el("span", "", `Tahap ${String(p + 1).padStart(2, "0")}: ${prev.label || prev.source_ref}`));
          prereqChips.append(pLbl);
        }
        prereqBox.append(prereqChips);
        card.append(prereqBox);
      }

      stepsHost.append(card);
    });
  };

  const renderOptions = () => {
    const q = (searchInput?.value || "").trim().toLocaleLowerCase("id");
    const filtered = options.filter((o) => {
      if (activeKind && o.kind !== activeKind) return false;
      if (!q) return true;
      return `${o.label || ""} ${o.source_ref || ""} ${o.summary || ""}`.toLocaleLowerCase("id").includes(q);
    });
    pickerList.replaceChildren();
    if (!filtered.length) {
      pickerList.append(el("p", "subtle", "Tidak ada materi terbit yang cocok. Pastikan kursus Moodle atau konten sudah diterbitkan."));
      return;
    }
    for (const opt of filtered.slice(0, 40)) {
      const row = el("div", "picker-row");
      const info = el("div", "picker-info");
      info.append(el("strong", "", opt.label || opt.source_ref));
      const meta = el("div", "row-actions");
      meta.append(el("span", "type-tag", KIND_LABELS[opt.kind] || opt.kind));
      if (opt.summary) meta.append(el("small", "subtle", opt.summary.slice(0, 72)));
      info.append(meta);
      const addBtn = el("button", "button button-quiet", "+ Tambah");
      addBtn.type = "button";
      addBtn.addEventListener("click", () => {
        const key = `step-${Date.now().toString(36)}-${items.length + 1}`;
        const prevKey = items.length ? [items[items.length - 1].key] : [];
        items.push({
          key,
          kind: opt.kind,
          source_ref: opt.source_ref,
          label: opt.label || opt.source_ref,
          summary: opt.summary || "",
          required: true,
          milestone: false,
          prerequisite_keys: prevKey,
        });
        renderSteps();
        toast?.(`"${opt.label || opt.source_ref}" ditambahkan ke jalur belajar.`, "success");
      });
      row.append(info, addBtn);
      pickerList.append(row);
    }
  };

  for (const tab of kindTabs) {
    tab.addEventListener("click", () => {
      activeKind = tab.dataset.lpKind || "";
      for (const t of kindTabs) t.setAttribute("aria-selected", String(t === tab));
      renderOptions();
    });
  }
  searchInput?.addEventListener("input", renderOptions);

  host._loadOptions = async () => {
    options = await fetchLPOptions();
    renderOptions();
  };
  host._setItems = (list) => {
    items = Array.isArray(list) ? list.map((it, i) => ({
      key: it.key || `step-${i + 1}`,
      kind: it.kind || "course",
      source_ref: it.source_ref || "",
      label: it.label || it.source_ref || "",
      summary: it.summary || "",
      required: it.required !== false,
      milestone: Boolean(it.milestone),
      prerequisite_keys: Array.isArray(it.prerequisite_keys) ? [...it.prerequisite_keys] : [],
    })) : [];
    renderSteps();
  };

  renderSteps();
  host._loadOptions();
}

/* ==========================================================================
   2. Training Program Courses & Cohorts Builder ([data-tp-builder])
   ========================================================================== */
let tpCoursesCache = null;
async function fetchMoodleCourses() {
  if (tpCoursesCache) return tpCoursesCache;
  try {
    const r = await fetch("/admin/api/training-programs/course-options");
    if (!r.ok) return [];
    const j = await r.json();
    tpCoursesCache = Array.isArray(j.data) ? j.data : [];
    return tpCoursesCache;
  } catch {
    return [];
  }
}

function initTrainingBuilder(host, toast) {
  const coursesHidden = host.querySelector('input[name="courses_json"]');
  const cohortsHidden = host.querySelector('input[name="cohorts_json"]');
  const coursePicker = host.querySelector("[data-tp-course-options]");
  const courseSearch = host.querySelector("[data-tp-course-search]");
  const selectedCoursesHost = host.querySelector("[data-tp-selected-courses]");
  const cohortsHost = host.querySelector("[data-tp-cohorts]");
  const addCohortBtn = host.querySelector("[data-tp-add-cohort]");
  const summaryPill = host.querySelector("[data-tp-summary]");
  if (!coursesHidden || !cohortsHidden || !selectedCoursesHost || !cohortsHost) return;

  let catalog = [];
  let courses = [];
  let cohorts = [];

  const sync = () => {
    coursesHidden.value = JSON.stringify(courses.map((c) => ({moodle_course_id: Number(c.moodle_course_id), required: Boolean(c.required)})));
    cohortsHidden.value = JSON.stringify(cohorts);
    if (summaryPill) summaryPill.textContent = `${courses.length} Kursus Moodle · ${cohorts.length} Gelombang`;
  };

  const renderSelectedCourses = () => {
    sync();
    selectedCoursesHost.replaceChildren();
    if (!courses.length) {
      selectedCoursesHost.append(el("p", "empty", "Belum ada kursus Moodle dipilih. Pilih minimal satu kursus formal dari daftar di atas."));
      return;
    }
    courses.forEach((c, idx) => {
      const card = el("div", "builder-card");
      const head = el("div", "builder-card-head");
      const info = el("div", "row-actions");
      info.append(
        el("span", "status-pill", `#${idx + 1}`),
        el("strong", "", c.full_name || `Kursus Moodle #${c.moodle_course_id}`),
        el("span", "type-tag", c.short_name || `ID ${c.moodle_course_id}`)
      );
      const actions = el("div", "row-actions");
      const reqLbl = el("label", "builder-check");
      const reqCb = el("input");
      reqCb.type = "checkbox";
      reqCb.checked = Boolean(c.required);
      reqCb.addEventListener("change", () => { c.required = reqCb.checked; sync(); });
      reqLbl.append(reqCb, el("span", "", "Wajib"));
      const upBtn = el("button", "button button-quiet", "↑");
      upBtn.type = "button"; upBtn.disabled = idx === 0; upBtn.setAttribute("aria-label", "Naikkan urutan kursus");
      upBtn.addEventListener("click", () => { [courses[idx - 1], courses[idx]] = [courses[idx], courses[idx - 1]]; renderSelectedCourses(); });
      const downBtn = el("button", "button button-quiet", "↓");
      downBtn.type = "button"; downBtn.disabled = idx === courses.length - 1; downBtn.setAttribute("aria-label", "Turunkan urutan kursus");
      downBtn.addEventListener("click", () => { [courses[idx], courses[idx + 1]] = [courses[idx + 1], courses[idx]]; renderSelectedCourses(); });
      const delBtn = el("button", "button button-quiet", "Hapus");
      delBtn.type = "button";
      delBtn.addEventListener("click", () => { courses.splice(idx, 1); renderSelectedCourses(); });
      actions.append(reqLbl, upBtn, downBtn, delBtn);
      head.append(info, actions);
      card.append(head);
      selectedCoursesHost.append(card);
    });
  };

  const renderCoursePicker = () => {
    const q = (courseSearch?.value || "").trim().toLocaleLowerCase("id");
    const list = catalog.filter((c) => !q || `${c.full_name || ""} ${c.short_name || ""} ${c.id || ""}`.toLocaleLowerCase("id").includes(q));
    coursePicker.replaceChildren();
    if (!list.length) {
      coursePicker.append(el("p", "subtle", "Daftar kursus Moodle tidak ditemukan atau sedang disinkronkan."));
      return;
    }
    for (const c of list.slice(0, 30)) {
      const cid = Number(c.id || c.moodle_course_id);
      if (cid <= 1) continue;
      const row = el("div", "picker-row");
      const info = el("div", "picker-info");
      info.append(el("strong", "", c.full_name || c.short_name || `Kursus #${cid}`));
      info.append(el("small", "subtle", `${c.short_name || "Moodle"} · ID #${cid}${c.category ? " · " + c.category : ""}`));
      const btn = el("button", "button button-quiet", "+ Pilih Kursus");
      btn.type = "button";
      btn.addEventListener("click", () => {
        if (courses.some((x) => Number(x.moodle_course_id) === cid)) {
          toast?.("Kursus Moodle tersebut sudah ada di kurikulum.", "warning");
          return;
        }
        courses.push({moodle_course_id: cid, short_name: c.short_name || "", full_name: c.full_name || "", required: true});
        renderSelectedCourses();
        toast?.(`Kursus "${c.full_name || cid}" ditambahkan.`, "success");
      });
      row.append(info, btn);
      coursePicker.append(row);
    }
  };

  const renderCohorts = () => {
    sync();
    cohortsHost.replaceChildren();
    if (!cohorts.length) {
      cohortsHost.append(el("p", "empty", "Belum ada gelombang jadwal. Klik '+ Tambah Gelombang' untuk menentukan jadwal & kuota peserta."));
      return;
    }
    cohorts.forEach((coh, idx) => {
      const card = el("div", "builder-card");
      const head = el("div", "builder-card-head");
      head.append(el("strong", "", `Gelombang ${idx + 1}`));
      const delBtn = el("button", "button button-quiet", "Hapus Gelombang");
      delBtn.type = "button";
      delBtn.addEventListener("click", () => { cohorts.splice(idx, 1); renderCohorts(); });
      head.append(delBtn);

      const r1 = el("div", "form-three-col");
      const lWrap = el("label", "", "Nama Gelombang *");
      const lInp = el("input"); lInp.type = "text"; lInp.value = coh.label || ""; lInp.placeholder = "Gelombang 1 — Q4 2026";
      lInp.addEventListener("input", () => { coh.label = lInp.value; sync(); });
      lWrap.append(lInp);

      const sWrap = el("label", "", "Status Gelombang");
      const sSel = el("select");
      for (const [v, t] of [["scheduled", "Terjadwal / Dibuka"], ["completed", "Selesai"], ["cancelled", "Dibatalkan"]]) {
        const o = el("option", "", t); o.value = v; if ((coh.status || "scheduled") === v) o.selected = true;
        sSel.append(o);
      }
      sSel.addEventListener("change", () => { coh.status = sSel.value; sync(); });
      sWrap.append(sSel);

      const cWrap = el("label", "", "Kuota Kapasitas");
      const cInp = el("input"); cInp.type = "number"; cInp.min = "0"; cInp.value = String(coh.capacity ?? 50);
      cInp.addEventListener("input", () => { coh.capacity = Number(cInp.value || 0); sync(); });
      cWrap.append(cInp);
      r1.append(lWrap, sWrap, cWrap);

      const r2 = el("div", "form-two-col");
      const mkDate = (labelText, key) => {
        const w = el("label", "", labelText);
        const inp = el("input"); inp.type = "datetime-local"; inp.value = coh[key] || "";
        inp.addEventListener("change", () => { coh[key] = inp.value; sync(); });
        w.append(inp);
        return w;
      };
      r2.append(mkDate("Mulai Pelatihan (WIB)", "starts_at"), mkDate("Selesai Pelatihan (WIB)", "ends_at"));

      const r3 = el("div", "form-two-col");
      r3.append(mkDate("Buka Pendaftaran (WIB)", "enrollment_opens_at"), mkDate("Tutup Pendaftaran (WIB)", "enrollment_closes_at"));

      card.append(head, r1, r2, r3);
      cohortsHost.append(card);
    });
  };

  addCohortBtn?.addEventListener("click", () => {
    cohorts.push({
      label: `Gelombang ${cohorts.length + 1}`,
      status: "scheduled",
      capacity: 50,
      starts_at: "",
      ends_at: "",
      enrollment_opens_at: "",
      enrollment_closes_at: "",
    });
    renderCohorts();
    toast?.("Gelombang baru ditambahkan.", "info");
  });
  courseSearch?.addEventListener("input", renderCoursePicker);

  host._loadOptions = async () => {
    catalog = await fetchMoodleCourses();
    renderCoursePicker();
  };
  host._setTrainingData = (courseList, cohortList) => {
    courses = Array.isArray(courseList) ? courseList.map((c) => ({
      moodle_course_id: Number(c.moodle_course_id),
      short_name: c.short_name || "",
      full_name: c.full_name || "",
      required: c.required !== false,
    })) : [];
    cohorts = Array.isArray(cohortList) ? cohortList.map((c) => ({
      id: c.id || "",
      label: c.label || "",
      status: ["scheduled", "completed", "cancelled"].includes(c.status) ? c.status : "scheduled",
      capacity: Number(c.capacity ?? 50),
      starts_at: toDatetimeLocalWIB(c.starts_at),
      ends_at: toDatetimeLocalWIB(c.ends_at),
      enrollment_opens_at: toDatetimeLocalWIB(c.enrollment_opens_at),
      enrollment_closes_at: toDatetimeLocalWIB(c.enrollment_closes_at),
    })) : [];
    renderSelectedCourses();
    renderCohorts();
  };

  renderSelectedCourses();
  renderCohorts();
  host._loadOptions();
}

/* ==========================================================================
   3. Media Gallery Asset Picker ([data-mg-builder])
   ========================================================================== */
let mediaCatalogCache = null;
async function fetchMediaCatalog() {
  if (mediaCatalogCache) return mediaCatalogCache;
  try {
    const r = await fetch("/admin/api/media-library/options");
    if (!r.ok) return [];
    const j = await r.json();
    mediaCatalogCache = Array.isArray(j.data) ? j.data : [];
    return mediaCatalogCache;
  } catch {
    return [];
  }
}

function initMediaGalleryBuilder(host, toast) {
  const hidden = host.querySelector('input[name="items_json"]');
  const pickerHost = host.querySelector("[data-mg-options]");
  const searchInput = host.querySelector("[data-mg-search]");
  const selectedHost = host.querySelector("[data-mg-selected]");
  const summaryPill = host.querySelector("[data-mg-summary]");
  if (!hidden || !pickerHost || !selectedHost) return;

  let catalog = [];
  let items = [];

  const sync = () => {
    hidden.value = JSON.stringify(items.map((it, idx) => ({
      media_id: it.media_id,
      sort_order: (idx + 1) * 10,
      featured: Boolean(it.featured),
      caption: it.caption || "",
      alt_text: it.alt_text || "",
      decorative: Boolean(it.decorative),
      transcript: it.transcript || "",
    })));
    if (summaryPill) summaryPill.textContent = `${items.length} Aset Dipilih`;
  };

  const renderSelected = () => {
    sync();
    selectedHost.replaceChildren();
    if (!items.length) {
      selectedHost.append(el("p", "empty", "Belum ada aset dipilih. Pilih gambar atau media dari Pustaka Media di atas."));
      return;
    }
    items.forEach((it, idx) => {
      const card = el("div", "builder-card");
      const head = el("div", "builder-card-head");
      const left = el("div", "row-actions");
      const thumb = el("img", "dz-thumb");
      thumb.src = `/admin/media/${encodeURIComponent(it.media_id)}/content`;
      thumb.alt = "";
      left.append(thumb, el("strong", "", it.display_filename || it.media_id));
      const right = el("div", "row-actions");
      const featLbl = el("label", "builder-check");
      const featCb = el("input"); featCb.type = "checkbox"; featCb.checked = Boolean(it.featured);
      featCb.addEventListener("change", () => { it.featured = featCb.checked; sync(); });
      featLbl.append(featCb, el("span", "", "Unggulan"));
      const decLbl = el("label", "builder-check");
      const decCb = el("input"); decCb.type = "checkbox"; decCb.checked = Boolean(it.decorative);
      decCb.addEventListener("change", () => { it.decorative = decCb.checked; sync(); });
      decLbl.append(decCb, el("span", "", "Dekoratif"));
      const upBtn = el("button", "button button-quiet", "↑"); upBtn.type = "button"; upBtn.disabled = idx === 0; upBtn.setAttribute("aria-label", "Naikkan urutan aset");
      upBtn.addEventListener("click", () => { [items[idx - 1], items[idx]] = [items[idx], items[idx - 1]]; renderSelected(); });
      const downBtn = el("button", "button button-quiet", "↓"); downBtn.type = "button"; downBtn.disabled = idx === items.length - 1; downBtn.setAttribute("aria-label", "Turunkan urutan aset");
      downBtn.addEventListener("click", () => { [items[idx], items[idx + 1]] = [items[idx + 1], items[idx]]; renderSelected(); });
      const delBtn = el("button", "button button-quiet", "Hapus"); delBtn.type = "button";
      delBtn.addEventListener("click", () => { items.splice(idx, 1); renderSelected(); });
      right.append(featLbl, decLbl, upBtn, downBtn, delBtn);
      head.append(left, right);

      const row = el("div", "form-two-col");
      const capWrap = el("label", "", "Caption");
      const capInp = el("input"); capInp.type = "text"; capInp.value = it.caption || "";
      capInp.addEventListener("input", () => { it.caption = capInp.value; sync(); });
      capWrap.append(capInp);

      const altWrap = el("label", "", "Teks Alternatif (Alt)");
      const altInp = el("input"); altInp.type = "text"; altInp.value = it.alt_text || "";
      altInp.addEventListener("input", () => { it.alt_text = altInp.value; sync(); });
      altWrap.append(altInp);
      row.append(capWrap, altWrap);

      const trWrap = el("label", "", "Transkrip Video / Keterangan Aksesibilitas (opsional)");
      const trInp = el("input"); trInp.type = "text"; trInp.value = it.transcript || ""; trInp.placeholder = "Transkrip ringkas untuk aset video…";
      trInp.addEventListener("input", () => { it.transcript = trInp.value; sync(); });
      trWrap.append(trInp);

      card.append(head, row, trWrap);
      selectedHost.append(card);
    });
  };

  const renderPicker = () => {
    const q = (searchInput?.value || "").trim().toLocaleLowerCase("id");
    const list = catalog.filter((m) => !q || `${m.display_filename || ""} ${m.title || ""} ${m.detected_mime_type || ""}`.toLocaleLowerCase("id").includes(q));
    pickerHost.replaceChildren();
    if (!list.length) {
      pickerHost.append(el("p", "subtle", "Pustaka Media kosong atau belum ada aset yang cocok."));
      return;
    }
    for (const m of list.slice(0, 30)) {
      const row = el("div", "picker-row");
      const left = el("div", "row-actions");
      const thumb = el("img", "dz-thumb");
      thumb.src = `/admin/media/${encodeURIComponent(m.id)}/content`;
      thumb.alt = "";
      const info = el("div", "picker-info");
      info.append(el("strong", "", m.display_filename || m.title || m.id));
      info.append(el("small", "subtle", m.detected_mime_type || "media"));
      left.append(thumb, info);
      const btn = el("button", "button button-quiet", "+ Pilih");
      btn.type = "button";
      btn.addEventListener("click", () => {
        if (items.some((x) => x.media_id === m.id)) {
          toast?.("Aset media sudah dipilih dalam koleksi ini.", "warning");
          return;
        }
        items.push({
          media_id: m.id,
          display_filename: m.display_filename || m.title || m.id,
          caption: m.caption || "",
          alt_text: m.alt_text || m.display_filename || "",
          featured: items.length === 0,
          decorative: false,
        });
        renderSelected();
        toast?.(`Aset "${m.display_filename || m.id}" ditambahkan ke galeri.`, "success");
      });
      row.append(left, btn);
      pickerHost.append(row);
    }
  };

  searchInput?.addEventListener("input", renderPicker);
  const directUploadBtn = host.querySelector("[data-mg-direct-upload]");
  directUploadBtn?.addEventListener("click", () => {
    openMediaStudio({
      initialTab: "upload",
      filter: "all",
      title: "Unggah Langsung Aset ke Koleksi Galeri",
      onSelect: (m) => {
        if (!m?.id) return;
        if (!catalog.some((x) => x.id === m.id)) catalog.unshift(m);
        if (!items.some((x) => x.media_id === m.id)) {
          items.push({
            media_id: m.id,
            display_filename: m.display_filename || m.title || m.id,
            caption: m.caption || "",
            alt_text: m.alt_text || m.display_filename || "",
            featured: items.length === 0,
            decorative: false,
            transcript: "",
          });
        }
        renderPicker();
        renderSelected();
        toast?.(`Aset "${m.display_filename || m.id}" diunggah & langsung masuk koleksi.`, "success");
      },
    }, toast);
  });
  host._loadOptions = async () => {
    catalog = await fetchMediaCatalog();
    renderPicker();
  };
  host._setGalleryItems = (list) => {
    items = Array.isArray(list) ? list.map((it) => ({
      media_id: it.media_id || "",
      display_filename: it.display_filename || it.media_id || "",
      caption: it.caption || "",
      alt_text: it.alt_text || "",
      featured: Boolean(it.featured),
      decorative: Boolean(it.decorative),
      transcript: it.transcript || "",
    })) : [];
    renderSelected();
  };

  renderSelected();
  host._loadOptions();
}

export function initRelationBuilders(toast) {
  for (const host of document.querySelectorAll("[data-lp-builder]")) initLearningPathBuilder(host, toast);
  for (const host of document.querySelectorAll("[data-tp-builder]")) initTrainingBuilder(host, toast);
  for (const host of document.querySelectorAll("[data-mg-builder]")) initMediaGalleryBuilder(host, toast);
  initMediaFields(toast);
}

/* ==========================================================================
   3B. Dual-Mode Media Studio Modal (#modal-media-studio) & [data-media-field]
   ========================================================================== */
let mediaStudioState = null;

function isImageMime(mime, name = "") {
  const m = (mime || "").toLowerCase();
  if (m.startsWith("image/")) return true;
  return /\.(png|jpe?g|webp|gif|svg)$/i.test(name || "");
}

function ensureMediaStudio(toast) {
  if (mediaStudioState) return mediaStudioState;
  const dlg = document.getElementById("modal-media-studio");
  if (!dlg) return null;
  const titleEl = dlg.querySelector("[data-ms-title]");
  const tabs = [...dlg.querySelectorAll("[data-ms-tab]")];
  const panes = [...dlg.querySelectorAll("[data-ms-pane]")];
  const filters = [...dlg.querySelectorAll("[data-ms-filter]")];
  const searchInp = dlg.querySelector("[data-ms-search]");
  const listHost = dlg.querySelector("[data-ms-list]");
  const uploadForm = dlg.querySelector("[data-ms-upload-form]");
  const uploadBtn = dlg.querySelector("[data-ms-upload-btn]");
  const uploadErr = dlg.querySelector("[data-ms-upload-err]");
  const dzList = dlg.querySelector("[data-dz-list]");

  let activeTab = "library";
  let activeFilter = "all";
  let onSelectCb = null;
  let catalog = [];

  const switchTab = (tabName) => {
    activeTab = tabName === "upload" ? "upload" : "library";
    for (const t of tabs) t.setAttribute("aria-selected", String(t.dataset.msTab === activeTab));
    for (const p of panes) p.hidden = p.dataset.msPane !== activeTab;
    if (activeTab === "library") renderList();
  };

  const renderList = () => {
    if (!listHost) return;
    const q = (searchInp?.value || "").trim().toLocaleLowerCase("id");
    const filtered = catalog.filter((m) => {
      const img = isImageMime(m.detected_mime_type || m.mime_type, m.display_filename || m.title);
      if (activeFilter === "image" && !img) return false;
      if (activeFilter === "file" && img) return false;
      if (!q) return true;
      return `${m.display_filename || ""} ${m.title || ""} ${m.detected_mime_type || ""} ${m.caption || ""}`.toLocaleLowerCase("id").includes(q);
    });
    listHost.replaceChildren();
    if (!filtered.length) {
      listHost.append(el("p", "empty", "Tidak ada aset yang cocok di Pustaka Media. Anda dapat beralih ke tab Unggah Langsung."));
      return;
    }
    for (const m of filtered.slice(0, 40)) {
      const card = el("div", "ms-card");
      const img = isImageMime(m.detected_mime_type || m.mime_type, m.display_filename || m.title);
      const thumbWrap = el("div", "ms-thumb");
      if (img) {
        const im = el("img");
        im.src = `/admin/media/${encodeURIComponent(m.id)}/content`;
        im.alt = m.alt_text || m.display_filename || "";
        im.loading = "lazy";
        thumbWrap.append(im);
      } else {
        thumbWrap.append(el("span", "type-tag", (m.detected_mime_type || "DOKUMEN").split("/").pop().toUpperCase()));
      }
      const meta = el("div", "picker-info");
      meta.append(el("strong", "", m.display_filename || m.title || m.id));
      meta.append(el("small", "subtle", m.detected_mime_type || "media"));
      const chooseBtn = el("button", "button button-primary", "Pilih");
      chooseBtn.type = "button";
      chooseBtn.addEventListener("click", () => {
        const selected = {
          id: m.id,
          display_filename: m.display_filename || m.title || m.id,
          title: m.title || m.display_filename || m.id,
          detected_mime_type: m.detected_mime_type || m.mime_type || "",
          alt_text: m.alt_text || "",
          caption: m.caption || "",
          url: `/api/v1/media/${m.id}/content`,
          admin_thumb: `/admin/media/${m.id}/content`,
        };
        dlg.close();
        onSelectCb?.(selected);
      });
      card.append(thumbWrap, meta, chooseBtn);
      listHost.append(card);
    }
  };

  for (const t of tabs) {
    t.addEventListener("click", () => switchTab(t.dataset.msTab));
  }
  for (const f of filters) {
    f.addEventListener("click", () => {
      activeFilter = f.dataset.msFilter || "all";
      for (const x of filters) x.setAttribute("aria-selected", String(x === f));
      renderList();
    });
  }
  searchInp?.addEventListener("input", renderList);

  uploadForm?.addEventListener("submit", async (ev) => {
    ev.preventDefault();
    if (uploadErr) { uploadErr.hidden = true; uploadErr.textContent = ""; }
    const fileInput = uploadForm.querySelector('input[type="file"]');
    if (!fileInput?.files?.length) {
      if (uploadErr) { uploadErr.textContent = "Pilih berkas terlebih dahulu."; uploadErr.hidden = false; }
      return;
    }
    const csrf = document.querySelector('meta[name="tb-csrf"]')?.content || uploadForm.querySelector('input[name="csrf_token"]')?.value || "";
    const fd = new FormData(uploadForm);
    if (uploadBtn) { uploadBtn.disabled = true; uploadBtn.textContent = "Mengunggah ke Pustaka Media…"; }
    try {
      const resp = await fetch("/admin/api/media/upload", {
        method: "POST",
        headers: csrf ? {"X-CSRF-Token": csrf} : {},
        body: fd,
      });
      const data = await resp.json().catch(() => ({}));
      if (!resp.ok || data.error) {
        const msg = data.error || "Unggahan gagal divalidasi oleh server.";
        if (uploadErr) { uploadErr.textContent = msg; uploadErr.hidden = false; }
        toast?.(msg, "error");
        return;
      }
      // Prepend newly uploaded asset to shared cache & reset form
      mediaCatalogCache = [data, ...(mediaCatalogCache || []).filter((x) => x.id !== data.id)];
      catalog = mediaCatalogCache;
      uploadForm.reset();
      if (dzList) dzList.replaceChildren();
      dlg.close();
      toast?.(`Berkas "${data.display_filename || data.id}" berhasil diunggah & dipilih.`, "success");
      onSelectCb?.(data);
    } catch {
      const msg = "Koneksi terputus saat mengunggah berkas.";
      if (uploadErr) { uploadErr.textContent = msg; uploadErr.hidden = false; }
      toast?.(msg, "error");
    } finally {
      if (uploadBtn) { uploadBtn.disabled = false; uploadBtn.textContent = "Unggah & Gunakan Sekarang"; }
    }
  });

  mediaStudioState = {
    async open({initialTab = "library", filter = "all", title = "Pilih dari Pustaka Media atau Unggah Langsung", onSelect} = {}) {
      onSelectCb = onSelect;
      if (titleEl) titleEl.textContent = title;
      activeFilter = filter;
      for (const x of filters) x.setAttribute("aria-selected", String(x.dataset.msFilter === activeFilter));
      if (uploadErr) { uploadErr.hidden = true; uploadErr.textContent = ""; }
      switchTab(initialTab);
      if (!dlg.open) {
        dlg.showModal();
        document.body.classList.add("modal-open");
      }
      mediaCatalogCache = null;
      catalog = await fetchMediaCatalog();
      renderList();
    },
  };
  return mediaStudioState;
}

export function openMediaStudio(opts, toast) {
  const studio = ensureMediaStudio(toast);
  studio?.open(opts);
}

function initMediaFields(toast) {
  for (const box of document.querySelectorAll("[data-media-field]")) {
    if (box.dataset.mfInit) continue;
    box.dataset.mfInit = "1";
    const mode = box.dataset.mediaField || "id"; // "id" or "url"
    const filter = box.dataset.mediaFilter || "all";
    const input = box.querySelector('input[type="text"], input[type="url"], input[type="hidden"]');
    if (!input) continue;

    const actions = el("div", "media-field-actions");
    const libBtn = el("button", "button button-quiet", "Pustaka Media");
    libBtn.type = "button";
    const upBtn = el("button", "button", "Unggah Langsung");
    upBtn.type = "button";
    const clrBtn = el("button", "button button-quiet", "Hapus");
    clrBtn.type = "button";
    clrBtn.hidden = true;
    actions.append(libBtn, upBtn, clrBtn);

    const preview = el("div", "media-field-preview");
    preview.hidden = true;
    box.append(actions, preview);

    const renderPreview = (meta = null) => {
      const val = (input.value || "").trim();
      clrBtn.hidden = !val;
      if (!val) {
        preview.hidden = true;
        preview.replaceChildren();
        return;
      }
      preview.hidden = false;
      preview.replaceChildren();
      let thumbSrc = "";
      let isImg = true;
      if (meta) {
        isImg = isImageMime(meta.detected_mime_type, meta.display_filename);
        thumbSrc = meta.admin_thumb || `/admin/media/${encodeURIComponent(meta.id)}/content`;
      } else if (mode === "id") {
        thumbSrc = `/admin/media/${encodeURIComponent(val)}/content`;
      } else if (val.startsWith("/api/v1/media/")) {
        const mId = val.replace("/api/v1/media/", "").split("/")[0];
        thumbSrc = `/admin/media/${encodeURIComponent(mId)}/content`;
      } else if (val.startsWith("/") || val.startsWith("http://") || val.startsWith("https://")) {
        thumbSrc = val;
      }
      if (thumbSrc && isImg) {
        const img = el("img", "dz-thumb");
        img.src = thumbSrc;
        img.alt = "";
        img.addEventListener("error", () => { img.hidden = true; }, {once: true});
        preview.append(img);
      }
      const label = meta ? `${meta.display_filename || meta.title} (${meta.detected_mime_type || "media"})` : val;
      preview.append(el("small", "subtle", label));
    };

    const applyMedia = (m) => {
      if (!m) return;
      input.value = mode === "url" ? (m.url || `/api/v1/media/${m.id}/content`) : m.id;
      input.dispatchEvent(new Event("input", {bubbles: true}));
      input.dispatchEvent(new Event("change", {bubbles: true}));
      renderPreview(m);
    };

    libBtn.addEventListener("click", () => openMediaStudio({initialTab: "library", filter, onSelect: applyMedia}, toast));
    upBtn.addEventListener("click", () => openMediaStudio({initialTab: "upload", filter, onSelect: applyMedia}, toast));
    clrBtn.addEventListener("click", () => {
      input.value = "";
      input.dispatchEvent(new Event("input", {bubbles: true}));
      renderPreview(null);
    });
    input.addEventListener("input", () => renderPreview(null));
    renderPreview(null);
  }
}

export async function hydrateEditModalFromDetail(dialog, detailUrl, toast) {
  try {
    const r = await fetch(detailUrl);
    if (!r.ok) return;
    const raw = await r.json();
    const doc = raw.data || raw.session || raw;
    const setField = (name, val) => {
      if (val === undefined || val === null) return;
      const f = dialog.querySelector(`[name="${CSS.escape(name)}"]`);
      if (!f) return;
      if (f.type === "checkbox") f.checked = Boolean(val);
      else f.value = String(val);
      f.dispatchEvent(new Event("input", {bubbles: true}));
    };
    setField("eligibility_text", doc.eligibility_text);
    if (Array.isArray(doc.tags)) setField("tags", doc.tags.join(", "));
    setField("video_url", doc.video_url);
    setField("featured_media_id", doc.featured_media_id);
    setField("seo_title", doc.seo_title);
    setField("seo_description", doc.seo_description);
    setField("featured", doc.featured);
    setField("description", doc.description);
    setField("provider", doc.provider);
    setField("cover_image_url", doc.cover_image_url);
    setField("join_url", doc.join_url);
    setField("recording_url", doc.recording_url);
    setField("jp_credits", doc.jp_credits);
    setField("jp_channel", doc.jp_channel);
    setField("jp_mode", doc.jp_mode);
    if (Array.isArray(doc.speakers) && doc.speakers.length) setField("speaker", doc.speakers.join(", "));
    if (doc.starts_at) setField("starts_at", toDatetimeLocalWIB(doc.starts_at));
    if (doc.ends_at) setField("ends_at", toDatetimeLocalWIB(doc.ends_at));
    if (doc.start_at) setField("start_at", toDatetimeLocalWIB(doc.start_at));
    if (doc.end_at) setField("end_at", toDatetimeLocalWIB(doc.end_at));

    const lp = dialog.querySelector("[data-lp-builder]");
    if (lp && doc.version) lp._setItems?.(doc.version.items || []);
    const tp = dialog.querySelector("[data-tp-builder]");
    if (tp && (doc.courses || doc.cohorts)) tp._setTrainingData?.(doc.courses || [], doc.cohorts || []);
    const mg = dialog.querySelector("[data-mg-builder]");
    if (mg && doc.items) mg._setGalleryItems?.(doc.items || []);
  } catch {
    toast?.("Detail relasi gagal dimuat dari server.", "warning");
  }
}

/* ==========================================================================
   4. Admin Business Inspectors, Media Selects & Dynamic Cascades
   ========================================================================== */
function openInspector(titleText) {
  const dlg = document.getElementById("modal-admin-inspect");
  if (!dlg) return null;
  const titleEl = dlg.querySelector("[data-inspect-title]");
  const bodyEl = dlg.querySelector("[data-inspect-body]");
  if (titleEl) titleEl.textContent = titleText;
  if (bodyEl) bodyEl.replaceChildren(el("p", "subtle", "Memuat data langsung dari Portal API…"));
  dlg.showModal();
  document.body.classList.add("modal-open");
  return {dlg, bodyEl, csrf: bodyEl?.dataset.csrf || ""};
}

export function initAdminInteractiveInspectors(toast) {
  // Populate Pustaka Media dropdowns ([data-media-fill] & [data-media-select])
  const mediaFills = [...document.querySelectorAll("[data-media-fill]")];
  const mediaSelects = [...document.querySelectorAll("[data-media-select]")];
  if (mediaFills.length || mediaSelects.length) {
    fetchMediaCatalog().then((list) => {
      for (const sel of mediaFills) {
        for (const m of list) {
          const opt = el("option", "", `${m.display_filename || m.title || m.id} (${m.detected_mime_type || "media"})`);
          opt.value = `/api/v1/media/${m.id}/content`;
          sel.append(opt);
        }
        sel.addEventListener("change", () => {
          const targetName = sel.dataset.mediaFill;
          const inp = sel.closest("form")?.querySelector(`[name="${CSS.escape(targetName)}"]`);
          if (inp && sel.value) inp.value = sel.value;
        });
      }
      for (const sel of mediaSelects) {
        const cur = sel.dataset.currentValue || sel.value || "";
        for (const m of list) {
          if (sel.querySelector(`option[value="${CSS.escape(m.id)}"]`)) continue;
          const opt = el("option", "", `${m.display_filename || m.title || m.id} (${m.detected_mime_type || "media"})`);
          opt.value = m.id;
          if (cur && cur === m.id) opt.selected = true;
          sel.append(opt);
        }
      }
    });
  }

  // Manual Enrollment Program -> Cohort dynamic cascade
  for (const progSel of document.querySelectorAll("[data-enr-program-select]")) {
    const cohortSel = progSel.closest("form")?.querySelector("[data-enr-cohort-select]");
    if (!cohortSel) continue;
    progSel.addEventListener("change", () => {
      const opt = progSel.selectedOptions[0];
      cohortSel.replaceChildren();
      if (!opt || !opt.dataset.cohorts) {
        cohortSel.append(el("option", "", "— Pilih program terlebih dahulu —"));
        return;
      }
      try {
        const cohorts = JSON.parse(opt.dataset.cohorts) || [];
        if (!cohorts.length) {
          cohortSel.append(el("option", "", "— Program ini belum memiliki gelombang —"));
          return;
        }
        for (const c of cohorts) {
          const o = el("option", "", `${c.label || c.id} (${c.id})`);
          o.value = c.id;
          cohortSel.append(o);
        }
      } catch {
        cohortSel.append(el("option", "", "— Gagal memuat gelombang —"));
      }
    });
  }

  // Content Change Request Entity Type -> Target dynamic cascade
  const crTypeSel = document.querySelector("[data-cr-entity-type]");
  const crTargetSel = document.querySelector("[data-cr-target-select]");
  if (crTypeSel && crTargetSel) {
    const loadTargets = async () => {
      crTargetSel.replaceChildren(el("option", "", "Memuat daftar target…"));
      try {
        const r = await fetch(`/admin/api/change-requests/targets?entity_type=${encodeURIComponent(crTypeSel.value)}`);
        const j = r.ok ? await r.json() : {data: []};
        const rows = Array.isArray(j.data) ? j.data : [];
        crTargetSel.replaceChildren();
        if (!rows.length) {
          crTargetSel.append(el("option", "", "— Belum ada target tersedia untuk tipe ini —"));
          return;
        }
        for (const t of rows) {
          const o = el("option", "", t.title || t.id);
          o.value = t.id;
          crTargetSel.append(o);
        }
      } catch {
        crTargetSel.replaceChildren(el("option", "", "— Gagal memuat target —"));
      }
    };
    crTypeSel.addEventListener("change", loadTargets);
    loadTargets();
  }

  // Click delegation for SEO, Revisions, Media Usages, Webinar Attendance, Enrollment Progress, Audit Detail
  document.addEventListener("click", async (event) => {
    const seoBtn = event.target.closest("[data-open-seo]");
    if (seoBtn) {
      const dlg = document.getElementById("modal-admin-seo");
      const form = dlg?.querySelector("[data-seo-form]");
      if (!dlg || !form) return;
      const ctype = seoBtn.dataset.openSeo;
      const cid = seoBtn.dataset.seoId;
      form.action = `/admin/discoverability/${encodeURIComponent(ctype)}/${encodeURIComponent(cid)}`;
      dlg.showModal();
      document.body.classList.add("modal-open");
      try {
        const [profRes, catRes, tagRes] = await Promise.all([
          fetch(`/admin/api/discoverability/${encodeURIComponent(ctype)}/${encodeURIComponent(cid)}`),
          fetch("/admin/api/taxonomy/categories"),
          fetch("/admin/api/taxonomy/tags"),
        ]);
        const prof = profRes.ok ? await profRes.json() : {};
        const cats = catRes.ok ? ((await catRes.json()).data || []) : [];
        const tags = tagRes.ok ? ((await tagRes.json()).data || []) : [];
        const catSel = form.querySelector("[data-seo-cat]");
        if (catSel) {
          catSel.replaceChildren(el("option", "", "— Tanpa kategori —"));
          for (const c of cats) {
            const o = el("option", "", c.name || c.slug); o.value = c.id;
            if (prof.category_id === c.id) o.selected = true;
            catSel.append(o);
          }
        }
        const tagSel = form.querySelector("[data-seo-tags]");
        const selTags = new Set(Array.isArray(prof.tag_ids) ? prof.tag_ids : []);
        if (tagSel) {
          tagSel.replaceChildren();
          for (const t of tags) {
            const o = el("option", "", t.name || t.slug); o.value = t.id;
            if (selTags.has(t.id)) o.selected = true;
            tagSel.append(o);
          }
        }
        const setF = (n, v) => {
          const inp = form.querySelector(`[name="${CSS.escape(n)}"]`);
          if (!inp) return;
          if (inp.type === "checkbox") inp.checked = v !== false;
          else inp.value = v || "";
        };
        setF("slug", prof.slug || seoBtn.dataset.seoSlug || "");
        setF("seo_title", prof.seo_title);
        setF("meta_description", prof.meta_description);
        setF("social_title", prof.social_title);
        setF("social_description", prof.social_description);
        setF("social_media_id", prof.social_media_id);
        setF("canonical_path", prof.canonical_path);
        setF("indexable", prof.indexable);
      } catch {
        toast?.("Profil SEO gagal dimuat.", "warning");
      }
      return;
    }

    const revBtn = event.target.closest("[data-open-revisions]");
    if (revBtn) {
      const kind = revBtn.dataset.openRevisions;
      const cid = revBtn.dataset.revId;
      const ctx = openInspector(`Riwayat Revisi & Rollback — ${revBtn.dataset.revTitle || ""}`);
      if (!ctx) return;
      try {
        const r = await fetch(`/admin/api/${encodeURIComponent(kind)}/${encodeURIComponent(cid)}/revisions`);
        const j = r.ok ? await r.json() : {};
        const list = Array.isArray(j.data) ? j.data : (Array.isArray(j) ? j : []);
        ctx.bodyEl.replaceChildren();
        if (!list.length) { ctx.bodyEl.append(el("p", "subtle", "Belum ada riwayat revisi tersimpan untuk item ini.")); return; }
        const wrap = el("div", "builder-list");
        for (const rv of list) {
          const card = el("div", "builder-card");
          const head = el("div", "builder-card-head");
          head.append(el("strong", "", `Revisi #${rv.revision_no} — ${rv.title || ""}`));
          const form = el("form", "inline-action-form");
          form.method = "post";
          form.action = `/admin/${encodeURIComponent(kind)}/${encodeURIComponent(cid)}/rollback`;
          const ci = el("input"); ci.type = "hidden"; ci.name = "csrf_token"; ci.value = ctx.csrf;
          const ri = el("input"); ri.type = "hidden"; ri.name = "target_revision_no"; ri.value = String(rv.revision_no);
          const sub = el("button", "button button-quiet", `Kembalikan #${rv.revision_no}`); sub.type = "submit";
          form.append(ci, ri, sub);
          head.append(form);
          card.append(head, el("small", "subtle", `Dibuat: ${rv.created_at || "-"} · Oleh: ${rv.created_by || "editor"}`));
          wrap.append(card);
        }
        ctx.bodyEl.append(wrap);
      } catch {
        ctx.bodyEl.replaceChildren(el("p", "subtle", "Gagal memuat riwayat revisi."));
      }
      return;
    }

    const usageBtn = event.target.closest("[data-open-media-usages]");
    if (usageBtn) {
      const mid = usageBtn.dataset.openMediaUsages;
      const ctx = openInspector(`Penggunaan Aset Media — ${usageBtn.dataset.mediaTitle || mid}`);
      if (!ctx) return;
      try {
        const r = await fetch(`/admin/api/media/${encodeURIComponent(mid)}/usages`);
        const j = r.ok ? await r.json() : {};
        const usages = Array.isArray(j.usages) ? j.usages : [];
        ctx.bodyEl.replaceChildren();
        ctx.bodyEl.append(el("p", "", `Status: ${j.is_in_use ? `Sedang digunakan pada ${j.usage_count || usages.length} konten (tidak dapat diarsipkan sebelum dilepas).` : "Belum digunakan pada konten mana pun (aman diarsipkan)."}`));
        if (usages.length) {
          const ul = el("ul", "stack-list");
          for (const u of usages) {
            const li = el("li", "picker-row");
            const lbl = el("span", "", `[${u.entity_type}] ${u.entity_id} — Peran: ${u.usage_role || "featured"}`);
            const detachBtn = el("button", "button button-quiet", "Lepas Tautan");
            detachBtn.type = "button";
            detachBtn.addEventListener("click", async () => {
              detachBtn.disabled = true;
              try {
                const body = new URLSearchParams({
                  csrf_token: ctx.csrf,
                  entity_type: u.entity_type || "",
                  entity_id: u.entity_id || "",
                  usage_role: u.usage_role || "featured",
                });
                const dr = await fetch(`/admin/media/${encodeURIComponent(mid)}/detach`, {
                  method: "POST",
                  headers: {"Accept": "application/json", "X-CSRF-Token": ctx.csrf, "X-Requested-With": "fetch"},
                  body,
                });
                if (dr.ok) {
                  li.remove();
                  toast?.("Tautan penggunaan media berhasil dilepas.", "success");
                } else {
                  const dj = await dr.json().catch(() => ({}));
                  detachBtn.disabled = false;
                  toast?.(dj.error || "Gagal melepas tautan media.", "error");
                }
              } catch {
                detachBtn.disabled = false;
                toast?.("Gagal menghubungi server saat melepas tautan.", "error");
              }
            });
            li.append(lbl, detachBtn);
            ul.append(li);
          }
          ctx.bodyEl.append(ul);
        }
      } catch {
        ctx.bodyEl.replaceChildren(el("p", "subtle", "Gagal memuat daftar penggunaan aset."));
      }
      return;
    }

    const attBtn = event.target.closest("[data-open-attendance]");
    if (attBtn) {
      const wid = attBtn.dataset.openAttendance;
      const ctx = openInspector(`Daftar Peserta & Kehadiran — ${attBtn.dataset.webinarTitle || ""}`);
      if (!ctx) return;
      try {
        const r = await fetch(`/admin/api/webinars/${encodeURIComponent(wid)}`);
        const j = r.ok ? await r.json() : {};
        const attendees = Array.isArray(j.attendees) ? j.attendees : [];
        ctx.bodyEl.replaceChildren();
        if (!attendees.length) { ctx.bodyEl.append(el("p", "subtle", "Belum ada peserta terdaftar pada sesi webinar ini.")); return; }
        const stateLabels = {attended: "Hadir", registered: "Terdaftar", cancelled: "Batal"};
        const bulkBar = el("div", "section-head");
        bulkBar.append(el("span", "subtle", `${attendees.length} peserta terdaftar · Perubahan tersimpan instan tanpa memuat ulang halaman.`));
        const markAllBtn = el("button", "button button-primary", "Tandai Semua Hadir");
        markAllBtn.type = "button";
        bulkBar.append(markAllBtn);
        ctx.bodyEl.append(bulkBar);

        const wrap = el("div", "builder-list");
        const rowRefs = [];
        for (const a of attendees) {
          const card = el("div", "builder-card");
          const head = el("div", "builder-card-head");
          const info = el("div", "picker-info");
          const statusSub = el("small", "subtle", `${a.email || ""} · Status: ${stateLabels[a.attendance_state] || a.attendance_state || "Terdaftar"}`);
          info.append(el("strong", "", a.name || a.user_id || a.id), statusSub);
          const form = el("form", "inline-action-form");
          const sel = el("select"); sel.name = "status"; sel.setAttribute("aria-label", `Status kehadiran ${a.name || a.id}`);
          for (const [v, t] of [["attended", "Hadir"], ["registered", "Terdaftar"], ["cancelled", "Batal"]]) {
            const o = el("option", "", t); o.value = v; if (a.attendance_state === v) o.selected = true;
            sel.append(o);
          }
          const sub = el("button", "button button-primary", "Simpan"); sub.type = "submit";
          form.addEventListener("submit", async (ev) => {
            ev.preventDefault();
            sub.disabled = true;
            try {
              const resp = await fetch(`/admin/api/webinars/${encodeURIComponent(wid)}/attendance`, {
                method: "POST",
                headers: {"Content-Type": "application/json", "X-CSRF-Token": ctx.csrf},
                body: JSON.stringify({attendee_id: a.id, status: sel.value}),
              });
              const resj = await resp.json().catch(() => ({}));
              if (resp.ok) {
                statusSub.textContent = `${a.email || ""} · Status: ${stateLabels[sel.value] || sel.value}`;
                toast?.(`Kehadiran ${a.name || "peserta"} diperbarui menjadi ${stateLabels[sel.value] || sel.value}.`, "success");
              } else {
                toast?.(resj.error || "Gagal menyimpan kehadiran.", "error");
              }
            } catch {
              toast?.("Gagal menghubungi server saat menyimpan kehadiran.", "error");
            } finally {
              sub.disabled = false;
            }
          });
          form.append(sel, sub);
          head.append(info, form);
          card.append(head);
          wrap.append(card);
          rowRefs.push({id: a.id, email: a.email || "", sel, statusSub});
        }
        markAllBtn.addEventListener("click", async () => {
          markAllBtn.disabled = true;
          try {
            const resp = await fetch(`/admin/api/webinars/${encodeURIComponent(wid)}/attendance`, {
              method: "POST",
              headers: {"Content-Type": "application/json", "X-CSRF-Token": ctx.csrf},
              body: JSON.stringify({attendee_ids: rowRefs.map((x) => x.id), status: "attended"}),
            });
            const resj = await resp.json().catch(() => ({}));
            if (resp.ok) {
              for (const rr of rowRefs) {
                rr.sel.value = "attended";
                rr.statusSub.textContent = `${rr.email} · Status: Hadir`;
              }
              toast?.(`${resj.updated || rowRefs.length} peserta berhasil ditandai Hadir.`, "success");
            } else {
              toast?.(resj.error || "Gagal menandai semua peserta hadir.", "error");
            }
          } catch {
            toast?.("Gagal menghubungi server.", "error");
          } finally {
            markAllBtn.disabled = false;
          }
        });
        ctx.bodyEl.append(wrap);
      } catch {
        ctx.bodyEl.replaceChildren(el("p", "subtle", "Gagal memuat daftar peserta webinar."));
      }
      return;
    }

    const progBtn = event.target.closest("[data-open-enr-progress]");
    if (progBtn) {
      const eid = progBtn.dataset.openEnrProgress;
      const ctx = openInspector(`Progres Pembelajaran Moodle — ${progBtn.dataset.enrTitle || ""}`);
      if (!ctx) return;
      try {
        const r = await fetch(`/admin/api/enrollments/${encodeURIComponent(eid)}/progress`);
        const j = r.ok ? await r.json() : {};
        ctx.bodyEl.replaceChildren();
        if (j.error) { ctx.bodyEl.append(el("p", "subtle", j.error)); return; }
        ctx.bodyEl.append(el("p", "", `Kemajuan keseluruhan: ${Math.round(j.progress_percent || 0)}% (${j.completed_courses || 0} dari ${j.total_courses || 0} kursus selesai)`));
        const courses = Array.isArray(j.courses) ? j.courses : [];
        if (courses.length) {
          const ul = el("ul", "stack-list");
          for (const c of courses) {
            ul.append(el("li", "", `${c.full_name || c.short_name || `Kursus #${c.moodle_course_id}`} — ${c.completed ? "Selesai (100%)" : `${Math.round(c.progress || 0)}%`}`));
          }
          ctx.bodyEl.append(ul);
        }
      } catch {
        ctx.bodyEl.replaceChildren(el("p", "subtle", "Progres Moodle belum tersedia untuk pendaftaran ini."));
      }
      return;
    }

    const audBtn = event.target.closest("[data-open-audit-detail]");
    if (audBtn) {
      const aid = audBtn.dataset.openAuditDetail;
      const ctx = openInspector(`Detail Peristiwa Audit`);
      if (!ctx) return;
      try {
        const r = await fetch(`/admin/api/audit/${encodeURIComponent(aid)}`);
        const j = r.ok ? await r.json() : {};
        if (!r.ok || (!j.id && !j.event && !j.action)) {
          ctx.bodyEl.replaceChildren(el("p", "subtle", j.detail || j.error || "Detail peristiwa audit tidak ditemukan."));
          return;
        }
        const wrap = el("div", "audit-detail-wrap");
        const evName = j.event || j.action || "UNKNOWN_EVENT";
        const resVal = String(j.result || "UNKNOWN").toUpperCase();
        const tone = ["SUCCESS", "CREATED", "OK", "ALLOWED"].includes(resVal) ? "ok" : (resVal === "DENIED" || resVal === "FAILED") ? "breached" : "warning";
        let timeText = j.occurred_at || "—";
        if (j.occurred_at) {
          const dt = new Date(j.occurred_at);
          if (!Number.isNaN(dt.getTime())) {
            timeText = new Intl.DateTimeFormat("id-ID", {dateStyle: "long", timeStyle: "medium", timeZone: "Asia/Jakarta"}).format(dt) + " WIB";
          }
        }

        const banner = el("div", "audit-detail-head");
        const left = el("div");
        left.append(el("code", "audit-detail-event", evName), el("small", "subtle", timeText));
        banner.append(left, el("span", `sla-badge sla-${tone}`, resVal));
        wrap.append(banner);

        const kv = el("dl", "audit-detail-grid");
        const addKV = (label, value, copyable = false) => {
          const item = el("div", "audit-kv-item");
          item.append(el("dt", "", label));
          const dd = el("dd", "");
          dd.append(el("code", "", value || "—"));
          if (copyable && value) {
            const cbtn = el("button", "button button-quiet", "Salin");
            cbtn.type = "button";
            cbtn.dataset.copy = value;
            dd.append(" ", cbtn);
          }
          item.append(dd);
          kv.append(item);
        };
        addKV("ID Peristiwa", j.id || aid, true);
        addKV("Aktor (UUID)", j.actor_user_id || "sistem", Boolean(j.actor_user_id));
        addKV("Modul", j.module || "—");
        addKV("Tipe Target", j.target_type || "—");
        addKV("ID Target", j.target_id || "—", Boolean(j.target_id));
        addKV("IP Termasking", j.ip_masked || "Tidak tercatat");
        addKV("Correlation ID", j.correlation_id || "—", Boolean(j.correlation_id));
        wrap.append(kv);

        if (j.metadata && typeof j.metadata === "object" && Object.keys(j.metadata).length) {
          const metaBox = el("div", "audit-meta-box");
          metaBox.append(el("strong", "", "Metadata Tersanitasi"));
          const ul = el("ul", "stack-list");
          for (const [k, v] of Object.entries(j.metadata)) {
            ul.append(el("li", "", `${k}: ${v}`));
          }
          metaBox.append(ul);
          wrap.append(metaBox);
        }

        const rawDet = el("details", "audit-raw-details");
        rawDet.append(el("summary", "", "Lihat Payload JSON Mentah"), el("pre", "code-box", JSON.stringify(j, null, 2)));
        wrap.append(rawDet);

        ctx.bodyEl.replaceChildren(wrap);
      } catch {
        ctx.bodyEl.replaceChildren(el("p", "subtle", "Gagal memuat detail peristiwa audit."));
      }
      return;
    }

    const rnBtn = event.target.closest("[data-open-review-notes]");
    if (rnBtn) {
      const entityType = rnBtn.dataset.openReviewNotes;
      const entityId = rnBtn.dataset.rnId;
      const entityTitle = rnBtn.dataset.rnTitle || entityId;
      const ctx = openInspector(`Catatan Peninjauan — ${entityTitle}`);
      if (!ctx) return;

      const actionLabels = {
        request_changes: "Minta Revisi",
        approve: "Disetujui",
        reject: "Ditolak",
        publish: "Diterbitkan",
        draft: "Kembali ke Draf",
        comment: "Catatan Umum",
      };

      const renderNotes = async () => {
        try {
          const r = await fetch(`/admin/api/review-notes/${encodeURIComponent(entityType)}/${encodeURIComponent(entityId)}`);
          const j = r.ok ? await r.json() : {};
          const list = Array.isArray(j.data) ? j.data : (Array.isArray(j) ? j : []);

          const wrap = el("div", "review-notes-wrap");
          const listBox = el("div", "review-note-thread");
          if (!list.length) {
            listBox.append(el("p", "subtle", "Belum ada catatan peninjauan pada konten ini. Tambahkan catatan pertama di bawah."));
          } else {
            for (const n of list) {
              const card = el("article", "review-note-item");
              const head = el("div", "review-note-head");
              const author = el("strong", "", n.reviewer_name || n.reviewer_id || "Peninjau");
              const act = el("span", "type-tag", actionLabels[n.action] || n.action || "Catatan");
              let tStr = n.created_at || "";
              if (tStr) {
                const dt = new Date(tStr);
                if (!Number.isNaN(dt.getTime())) {
                  tStr = new Intl.DateTimeFormat("id-ID", {dateStyle: "medium", timeStyle: "short", timeZone: "Asia/Jakarta"}).format(dt) + " WIB";
                }
              }
              const meta = el("div", "row-actions");
              meta.append(author, act);
              head.append(meta, el("small", "subtle", tStr));
              card.append(head, el("p", "review-note-body", n.notes || ""));
              listBox.append(card);
            }
          }
          wrap.append(listBox);

          if (ctx.csrf) {
            const form = el("form", "admin-form-grid review-note-form");
            const actWrap = el("label", "", "Kategori Catatan");
            const actSel = el("select");
            actSel.name = "action";
            for (const [v, lbl] of [
              ["request_changes", "Minta Revisi / Catatan Editorial"],
              ["comment", "Catatan Umum / Klarifikasi"],
              ["approve", "Catatan Persetujuan"],
              ["reject", "Catatan Penolakan"],
            ]) {
              const o = el("option", "", lbl);
              o.value = v;
              actSel.append(o);
            }
            actWrap.append(actSel);

            const txtWrap = el("label", "", "Tulis Catatan Peninjauan *");
            const ta = el("textarea");
            ta.name = "notes";
            ta.rows = 3;
            ta.required = true;
            ta.placeholder = "Tuliskan masukan revisi, klarifikasi KIP/PDP, atau catatan persetujuan…";
            txtWrap.append(ta);

            const errP = el("p", "field-err-msg");
            errP.hidden = true;
            const actions = el("div", "row-actions");
            const subBtn = el("button", "button button-primary", "Kirim Catatan");
            subBtn.type = "submit";
            actions.append(subBtn);
            form.append(actWrap, txtWrap, errP, actions);

            form.addEventListener("submit", async (ev) => {
              ev.preventDefault();
              const notesVal = ta.value.trim();
              if (!notesVal) {
                errP.textContent = "Isi catatan tidak boleh kosong.";
                errP.hidden = false;
                return;
              }
              errP.hidden = true;
              subBtn.disabled = true;
              subBtn.textContent = "Menyimpan…";
              try {
                const postRes = await fetch("/admin/review-notes", {
                  method: "POST",
                  headers: {
                    "Content-Type": "application/json",
                    "Accept": "application/json",
                    "X-CSRF-Token": ctx.csrf,
                  },
                  body: JSON.stringify({
                    entity_type: entityType,
                    entity_id: entityId,
                    action: actSel.value,
                    notes: notesVal,
                  }),
                });
                if (!postRes.ok) {
                  const errJ = await postRes.json().catch(() => ({}));
                  throw new Error(errJ.error || "Gagal menyimpan catatan.");
                }
                toast?.("Catatan peninjauan berhasil ditambahkan.", "success");
                await renderNotes();
              } catch (e) {
                errP.textContent = e.message || "Gagal menyimpan catatan.";
                errP.hidden = false;
                subBtn.disabled = false;
                subBtn.textContent = "Kirim Catatan";
              }
            });
            wrap.append(form);
          }

          ctx.bodyEl.replaceChildren(wrap);
        } catch {
          ctx.bodyEl.replaceChildren(el("p", "subtle", "Gagal memuat riwayat catatan peninjauan."));
        }
      };
      await renderNotes();
      return;
    }

    const mevBtn = event.target.closest("[data-open-moodle-event]");
    if (mevBtn) {
      const mid = mevBtn.dataset.openMoodleEvent;
      const ctx = openInspector(`Inspektor Peristiwa Moodle #${mid}`);
      if (!ctx) return;
      try {
        const r = await fetch(`/admin/api/moodle/events/${encodeURIComponent(mid)}`);
        const j = r.ok ? await r.json() : {};
        if (!r.ok || (!j.id && !j.event_id)) {
          ctx.bodyEl.replaceChildren(el("p", "subtle", j.detail || j.error || "Detail peristiwa Moodle tidak ditemukan."));
          return;
        }
        const wrap = el("div", "audit-detail-wrap");
        const st = String(j.status || "pending").toLowerCase();
        const tone = st === "dead_letter" ? "breached" : st === "processed" ? "ok" : "warning";
        const fmtTime = (iso) => {
          if (!iso) return "—";
          const dt = new Date(iso);
          if (Number.isNaN(dt.getTime())) return iso;
          return new Intl.DateTimeFormat("id-ID", {dateStyle: "long", timeStyle: "medium", timeZone: "Asia/Jakarta"}).format(dt) + " WIB";
        };

        const banner = el("div", "audit-detail-head");
        const left = el("div");
        left.append(el("code", "audit-detail-event", j.event_type || "moodle_event"), el("small", "subtle", `Terjadi: ${fmtTime(j.occurred_at)}`));
        banner.append(left, el("span", `sla-badge sla-${tone}`, st));
        wrap.append(banner);

        const kv = el("dl", "audit-detail-grid");
        const addKV = (label, value, copyable = false) => {
          const item = el("div", "audit-kv-item");
          item.append(el("dt", "", label));
          const dd = el("dd", "");
          dd.append(el("code", "", value || "—"));
          if (copyable && value) {
            const cbtn = el("button", "button button-quiet", "Salin");
            cbtn.type = "button";
            cbtn.dataset.copy = String(value);
            dd.append(" ", cbtn);
          }
          item.append(dd);
          kv.append(item);
        };
        addKV("ID Antrean", String(j.id ?? mid), true);
        addKV("Event ID (Moodle)", j.event_id || "—", Boolean(j.event_id));
        addKV("Sumber & Skema", `${j.source || "moodle"} (v${j.schema_version || "1"})`);
        addKV("Subjek (User/Course)", j.subject_id || "—", Boolean(j.subject_id));
        addKV("Percobaan", `${j.attempts ?? 0} kali`);
        addKV("Kategori Galat", j.error_category || j.last_error || "Tidak ada");
        addKV("Diterima Portal", fmtTime(j.received_at));
        addKV("Selesai Diproses", fmtTime(j.processed_at));
        wrap.append(kv);

        if (st === "dead_letter" && ctx.csrf) {
          const reqForm = el("form", "inline-action-form");
          reqForm.method = "post";
          reqForm.action = `/admin/moodle/events/${encodeURIComponent(String(j.id ?? mid))}/requeue`;
          const ci = el("input"); ci.type = "hidden"; ci.name = "csrf_token"; ci.value = ctx.csrf;
          const ni = el("input"); ni.type = "hidden"; ni.name = "next"; ni.value = location.pathname + location.search;
          const btn = el("button", "button button-primary", "Antrekan Ulang Peristiwa Ini"); btn.type = "submit";
          reqForm.append(ci, ni, btn);
          wrap.append(reqForm);
        }

        const payBox = el("div", "audit-meta-box");
        payBox.append(el("strong", "", "Payload Peristiwa (JSON)"));
        let prettyPayload = "{}";
        try {
          const parsed = typeof j.payload === "string" ? JSON.parse(j.payload) : (j.payload || {});
          prettyPayload = JSON.stringify(parsed, null, 2);
        } catch {
          prettyPayload = String(j.payload || "{}");
        }
        payBox.append(el("pre", "code-box moodle-payload-pre", prettyPayload));
        wrap.append(payBox);

        ctx.bodyEl.replaceChildren(wrap);
      } catch {
        ctx.bodyEl.replaceChildren(el("p", "subtle", "Gagal memuat detail peristiwa Moodle."));
      }
    }
  });
}

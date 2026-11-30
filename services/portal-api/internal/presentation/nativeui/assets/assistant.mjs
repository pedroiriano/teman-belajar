// Asisten Belajar AI Native UI Module (Strict CSP, Zero External Dependencies, Multi-Turn Safe DOM Markdown & SSE)
function appendInlineFormatted(parent, text) {
  const tokenRe = /(\*\*[^*]+\*\*|`[^`]+`|\*[^*\n]+\*)/g;
  let lastIdx = 0;
  let match;
  while ((match = tokenRe.exec(text)) !== null) {
    if (match.index > lastIdx) {
      parent.append(document.createTextNode(text.slice(lastIdx, match.index)));
    }
    const tok = match[0];
    if (tok.startsWith("**") && tok.endsWith("**")) {
      const strong = document.createElement("strong");
      strong.textContent = tok.slice(2, -2);
      parent.append(strong);
    } else if (tok.startsWith("`") && tok.endsWith("`")) {
      const code = document.createElement("code");
      code.textContent = tok.slice(1, -1);
      parent.append(code);
    } else if (tok.startsWith("*") && tok.endsWith("*")) {
      const em = document.createElement("em");
      em.textContent = tok.slice(1, -1);
      parent.append(em);
    }
    lastIdx = tokenRe.lastIndex;
  }
  if (lastIdx < text.length) {
    parent.append(document.createTextNode(text.slice(lastIdx)));
  }
}

function renderFormattedMarkdown(container, markdown) {
  container.replaceChildren();
  const lines = String(markdown || "").split("\n");
  let listEl = null;

  for (const rawLine of lines) {
    const line = rawLine.trim();
    if (!line) {
      listEl = null;
      continue;
    }
    if (line.startsWith("### ") || line.startsWith("## ")) {
      listEl = null;
      const h = document.createElement("h4");
      h.className = "ai-md-heading";
      appendInlineFormatted(h, line.replace(/^#{2,4}\s+/, ""));
      container.append(h);
      continue;
    }
    if (line.startsWith("- ") || line.startsWith("* ") || /^\d+\.\s+/.test(line)) {
      const isOrdered = /^\d+\.\s+/.test(line);
      const wantTag = isOrdered ? "OL" : "UL";
      if (!listEl || listEl.tagName !== wantTag) {
        listEl = document.createElement(isOrdered ? "ol" : "ul");
        listEl.className = "ai-md-list";
        container.append(listEl);
      }
      const li = document.createElement("li");
      appendInlineFormatted(li, line.replace(/^(?:[-*]|\d+\.)\s+/, "").trim());
      listEl.append(li);
      continue;
    }
    listEl = null;
    const p = document.createElement("p");
    appendInlineFormatted(p, line);
    container.append(p);
  }
}

export function initAssistantModal(toast) {
  const modal = document.getElementById("ai-assistant-modal");
  if (!modal) return;

  const form = modal.querySelector("[data-ai-form]");
  const input = modal.querySelector("[data-ai-input]");
  const submitBtn = modal.querySelector("[data-ai-submit]");
  const stopBtn = modal.querySelector("[data-ai-stop]");
  const resetBtn = modal.querySelector("[data-ai-reset]");
  const logEl = modal.querySelector("[data-ai-log]");
  const modeBadge = modal.querySelector("[data-ai-mode-badge]");
  const defaultGreeting = logEl?.querySelector(".ai-msg-bot .ai-msg-text")?.textContent
    || "Halo! Saya Asisten Belajar AI Teman Belajar. Tanyakan syarat pendaftaran, prasyarat berjenjang, kuota gelombang, bobot JP ASN, hingga ringkasan materi pembelajaran.";

  let statusLoaded = false;
  let greetingText = defaultGreeting;
  let activeCtrl = null;
  let activeReqId = 0;
  let history = [];

  const syncBodyLock = () => {
    document.body.classList.toggle("modal-open", Boolean(document.querySelector("dialog[open]")));
  };

  const setBusy = (busy) => {
    if (submitBtn) {
      submitBtn.disabled = busy;
      submitBtn.hidden = busy;
      submitBtn.textContent = "Kirim";
    }
    if (stopBtn) stopBtn.hidden = !busy;
  };

  const stopActiveRequest = () => {
    if (activeCtrl) {
      activeCtrl.abort();
      activeCtrl = null;
    }
    activeReqId += 1;
    setBusy(false);
  };

  const loadStatus = () => {
    if (statusLoaded) return;
    statusLoaded = true;
    fetch("/api/public/assistant/status", {headers: {Accept: "application/json"}})
      .then((res) => (res.ok ? res.json() : null))
      .then((st) => {
        if (!st) return;
        const titleEl = document.getElementById("ai-modal-title");
        if (titleEl && st.assistant_name) titleEl.textContent = st.assistant_name;
        if (st.greeting_message) {
          greetingText = st.greeting_message;
          const firstGreeting = logEl?.querySelector(".ai-msg-bot .ai-msg-text");
          if (firstGreeting && logEl.children.length === 1) {
            firstGreeting.textContent = greetingText;
          }
        }
        if (modeBadge) {
          modeBadge.textContent = st.active_mode === "llm_rag"
            ? `RAG Lokal (${st.chat_model}) · ${st.indexed_documents || 0} dokumen`
            : `Pencarian Terstruktur · ${st.indexed_documents || 0} dokumen`;
        }
      })
      .catch(() => {});
  };

  const openModalWithPrompt = (prefill, autoSend) => {
    if (!modal.open) {
      modal.showModal();
      syncBodyLock();
    }
    loadStatus();
    if (typeof prefill === "string" && prefill.trim() !== "") {
      input.value = prefill.trim();
      if (autoSend) {
        askQuestion(prefill.trim());
        return;
      }
    }
    input?.focus();
  };

  modal.addEventListener("close", () => {
    stopActiveRequest();
    syncBodyLock();
  });

  stopBtn?.addEventListener("click", () => {
    stopActiveRequest();
    input?.focus();
  });

  resetBtn?.addEventListener("click", () => {
    stopActiveRequest();
    history = [];
    if (logEl) {
      logEl.replaceChildren();
      const row = document.createElement("div");
      row.className = "ai-msg ai-msg-bot";
      const body = document.createElement("div");
      body.className = "ai-msg-text";
      body.textContent = greetingText;
      row.append(body);
      logEl.append(row);
    }
    if (input) {
      input.value = "";
      input.focus();
    }
  });

  for (const btn of modal.querySelectorAll("[data-modal-close]")) {
    btn.addEventListener("click", () => modal.close());
  }

  for (const trigger of document.querySelectorAll("[data-open-assistant]")) {
    trigger.addEventListener("click", (ev) => {
      ev.preventDefault();
      openModalWithPrompt("", false);
    });
  }

  for (const homeBtn of document.querySelectorAll("[data-home-ask-ai]")) {
    homeBtn.addEventListener("click", (ev) => {
      ev.preventDefault();
      const homeInput = document.getElementById("home-search");
      const val = homeInput?.value?.trim() || "";
      openModalWithPrompt(val, val.length >= 2);
    });
  }

  for (const chip of modal.querySelectorAll("[data-ai-prompt]")) {
    chip.addEventListener("click", () => {
      const promptText = chip.dataset.aiPrompt || chip.textContent.trim();
      openModalWithPrompt(promptText, true);
    });
  }

  const appendUserBubble = (text) => {
    const row = document.createElement("div");
    row.className = "ai-msg ai-msg-user";
    const p = document.createElement("p");
    p.textContent = text;
    row.append(p);
    logEl.append(row);
    logEl.scrollTop = logEl.scrollHeight;
  };

  const createAssistantBubble = () => {
    const row = document.createElement("div");
    row.className = "ai-msg ai-msg-bot";
    const body = document.createElement("div");
    body.className = "ai-msg-text";
    body.textContent = "Menelusuri seluruh konten Teman Belajar…";
    const citsWrap = document.createElement("div");
    citsWrap.className = "ai-msg-citations";
    citsWrap.hidden = true;
    row.append(body, citsWrap);
    logEl.append(row);
    logEl.scrollTop = logEl.scrollHeight;
    return {row, body, citsWrap};
  };

  const renderCitations = (container, citations) => {
    if (!Array.isArray(citations) || citations.length === 0) return;
    container.replaceChildren();
    const label = document.createElement("p");
    label.className = "ai-cit-heading";
    label.textContent = "Sumber Referensi Resmi:";
    const list = document.createElement("div");
    list.className = "ai-cit-links";
    for (const cit of citations) {
      if (!cit?.url || !cit?.title) continue;
      const a = document.createElement("a");
      a.className = "ai-cit-pill";
      a.href = cit.url;
      a.textContent = cit.title;
      list.append(a);
    }
    container.append(label, list);
    container.hidden = false;
  };

  const processSSEBlock = (block, state) => {
    const cleanBlock = block.replace(/\r/g, "").trim();
    if (!cleanBlock) return;
    let eventName = "message";
    let dataLines = [];
    for (const line of cleanBlock.split("\n")) {
      if (line.startsWith("event:")) eventName = line.slice(6).trim();
      else if (line.startsWith("data:")) dataLines.push(line.slice(5).trim());
    }
    const dataStr = dataLines.join("\n");
    if (!dataStr) return;
    try {
      const parsed = JSON.parse(dataStr);
      if (eventName === "status" && parsed.text && !state.fullText) {
        state.bubble.body.textContent = parsed.text;
        logEl.scrollTop = logEl.scrollHeight;
      } else if (eventName === "delta" && parsed.text) {
        state.fullText += parsed.text;
        renderFormattedMarkdown(state.bubble.body, state.fullText);
        logEl.scrollTop = logEl.scrollHeight;
      } else if (eventName === "error") {
        state.errored = true;
        state.bubble.body.textContent = parsed.message || "Asisten Belajar tidak dapat menyelesaikan jawaban. Silakan coba lagi.";
        logEl.scrollTop = logEl.scrollHeight;
      } else if (eventName === "done") {
        state.doneReceived = true;
        if (!state.fullText && parsed.answer) {
          state.fullText = parsed.answer;
        }
        if (state.fullText) {
          renderFormattedMarkdown(state.bubble.body, state.fullText);
        }
        if (modeBadge && parsed.mode) {
          modeBadge.textContent = parsed.mode === "llm_rag"
            ? `RAG Lokal (${parsed.model || "Ollama"})`
            : "Pencarian Terstruktur Real-Time";
        }
        renderCitations(state.bubble.citsWrap, parsed.citations);
        logEl.scrollTop = logEl.scrollHeight;
      }
    } catch {}
  };

  const askQuestion = async (question) => {
    const q = question.trim();
    if (q.length < 2) {
      toast?.("Masukkan pertanyaan minimal 2 karakter.", "warning");
      return;
    }

    // Safely cancel any previous in-flight request without corrupting the new request state
    if (activeCtrl) {
      activeCtrl.abort();
      activeCtrl = null;
    }
    const reqId = ++activeReqId;
    const ctrl = new AbortController();
    activeCtrl = ctrl;

    const priorHistory = history.slice(-6);
    appendUserBubble(q);
    if (input) input.value = "";
    setBusy(true);

    const bubble = createAssistantBubble();
    const state = {bubble, fullText: "", doneReceived: false, errored: false};

    try {
      const resp = await fetch("/api/public/assistant/chat", {
        method: "POST",
        headers: {"Content-Type": "application/json", Accept: "text/event-stream, application/json"},
        body: JSON.stringify({question: q, stream: true, history: priorHistory}),
        signal: ctrl.signal,
      });

      if (activeReqId !== reqId) return;

      if (!resp.ok) {
        let errMsg = "Maaf, Asisten Belajar sedang sibuk atau pertanyaan di luar batas. Silakan coba lagi.";
        try {
          const errObj = await resp.json();
          if (errObj?.detail) errMsg = errObj.detail;
        } catch {}
        bubble.body.textContent = errMsg;
        return;
      }

      const contentType = resp.headers.get("Content-Type") || "";
      if (!contentType.includes("text/event-stream") || !resp.body) {
        const data = await resp.json();
        state.fullText = data.answer || "Tidak ada jawaban.";
        renderFormattedMarkdown(bubble.body, state.fullText);
        renderCitations(bubble.citsWrap, data.citations);
        history.push({role: "user", content: q}, {role: "assistant", content: state.fullText});
        if (history.length > 12) history = history.slice(-12);
        return;
      }

      const reader = resp.body.getReader();
      const decoder = new TextDecoder();
      let buffer = "";

      while (true) {
        const {value, done} = await reader.read();
        if (activeReqId !== reqId) {
          try { await reader.cancel(); } catch {}
          return;
        }
        if (done) break;
        buffer += decoder.decode(value, {stream: true}).replace(/\r\n/g, "\n");
        const blocks = buffer.split("\n\n");
        buffer = blocks.pop() || "";
        for (const block of blocks) {
          processSSEBlock(block, state);
        }
      }

      // Flush any trailing UTF-8 bytes and SSE block when stream closes
      buffer += decoder.decode().replace(/\r\n/g, "\n");
      if (buffer.trim()) {
        for (const block of buffer.split("\n\n")) {
          if (block.trim()) processSSEBlock(block, state);
        }
      }

      if (state.fullText) {
        history.push({role: "user", content: q}, {role: "assistant", content: state.fullText});
        if (history.length > 12) history = history.slice(-12);
      } else if (!state.errored) {
        bubble.body.textContent = "Maaf, respons tidak diterima lengkap. Silakan kirim ulang pertanyaan Anda.";
      }
    } catch (err) {
      if (err?.name === "AbortError") {
        if (!state.fullText) {
          bubble.body.textContent = "Permintaan sebelumnya dihentikan.";
        }
      } else {
        bubble.body.textContent = "Koneksi ke Asisten Belajar terputus. Silakan coba kirim pertanyaan kembali.";
      }
    } finally {
      // Only unlock controls if this request is still the latest active request
      if (activeReqId === reqId) {
        activeCtrl = null;
        setBusy(false);
        if (modal.open) input?.focus();
      }
    }
  };

  form?.addEventListener("submit", (ev) => {
    ev.preventDefault();
    askQuestion(input?.value || "");
  });
}

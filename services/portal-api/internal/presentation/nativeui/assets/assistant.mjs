// Asisten Belajar AI Native UI Module (Strict CSP, Zero External Dependencies, Safe DOM Markdown & SSE)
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
    if (line.startsWith("- ") || line.startsWith("* ")) {
      if (!listEl) {
        listEl = document.createElement("ul");
        listEl.className = "ai-md-list";
        container.append(listEl);
      }
      const li = document.createElement("li");
      appendInlineFormatted(li, line.slice(2).trim());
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
  const logEl = modal.querySelector("[data-ai-log]");
  const modeBadge = modal.querySelector("[data-ai-mode-badge]");
  let statusLoaded = false;
  let activeCtrl = null;

  const syncBodyLock = () => {
    document.body.classList.toggle("modal-open", Boolean(document.querySelector("dialog[open]")));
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
        const firstGreeting = logEl?.querySelector(".ai-msg-bot .ai-msg-text");
        if (firstGreeting && st.greeting_message && logEl.children.length === 1) {
          firstGreeting.textContent = st.greeting_message;
        }
        if (modeBadge) {
          modeBadge.textContent = st.active_mode === "llm_rag"
            ? `RAG Lokal (${st.chat_model})`
            : "Pencarian Terstruktur Real-Time";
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
    if (activeCtrl) {
      activeCtrl.abort();
      activeCtrl = null;
    }
    syncBodyLock();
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
    body.textContent = "Menelusuri katalog, syarat pelatihan, dan pusat pengetahuan…";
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

  const askQuestion = async (question) => {
    const q = question.trim();
    if (q.length < 2) {
      toast?.("Masukkan pertanyaan minimal 2 karakter.");
      return;
    }
    if (activeCtrl) activeCtrl.abort();
    activeCtrl = new AbortController();

    appendUserBubble(q);
    input.value = "";
    submitBtn.disabled = true;
    const bubble = createAssistantBubble();
    let fullText = "";

    try {
      const resp = await fetch("/api/public/assistant/chat", {
        method: "POST",
        headers: {"Content-Type": "application/json", Accept: "text/event-stream, application/json"},
        body: JSON.stringify({question: q, stream: true}),
        signal: activeCtrl.signal,
      });

      if (!resp.ok) {
        bubble.body.textContent = "Maaf, Asisten Belajar sedang sibuk atau pertanyaan di luar batas. Silakan coba lagi.";
        submitBtn.disabled = false;
        return;
      }

      const contentType = resp.headers.get("Content-Type") || "";
      if (!contentType.includes("text/event-stream") || !resp.body) {
        const data = await resp.json();
        renderFormattedMarkdown(bubble.body, data.answer || "Tidak ada jawaban.");
        renderCitations(bubble.citsWrap, data.citations);
        submitBtn.disabled = false;
        return;
      }

      const reader = resp.body.getReader();
      const decoder = new TextDecoder();
      let buffer = "";

      while (true) {
        const {value, done} = await reader.read();
        if (done) break;
        buffer += decoder.decode(value, {stream: true});
        const blocks = buffer.split("\n\n");
        buffer = blocks.pop() || "";

        for (const block of blocks) {
          let eventName = "message";
          let dataLine = "";
          for (const line of block.split("\n")) {
            if (line.startsWith("event:")) eventName = line.slice(6).trim();
            else if (line.startsWith("data:")) dataLine += line.slice(5).trim();
          }
          if (!dataLine) continue;
          try {
            const parsed = JSON.parse(dataLine);
            if (eventName === "delta" && parsed.text) {
              fullText += parsed.text;
              renderFormattedMarkdown(bubble.body, fullText);
              logEl.scrollTop = logEl.scrollHeight;
            } else if (eventName === "done") {
              if (!fullText && parsed.answer) {
                fullText = parsed.answer;
              }
              renderFormattedMarkdown(bubble.body, fullText);
              if (modeBadge && parsed.mode) {
                modeBadge.textContent = parsed.mode === "llm_rag"
                  ? `RAG Lokal (${parsed.model || "Ollama"})`
                  : "Pencarian Terstruktur Real-Time";
              }
              renderCitations(bubble.citsWrap, parsed.citations);
              logEl.scrollTop = logEl.scrollHeight;
            }
          } catch {}
        }
      }
    } catch (err) {
      if (err?.name !== "AbortError") {
        bubble.body.textContent = "Koneksi ke Asisten Belajar terputus. Silakan coba kembali.";
      }
    } finally {
      submitBtn.disabled = false;
      activeCtrl = null;
    }
  };

  form?.addEventListener("submit", (ev) => {
    ev.preventDefault();
    askQuestion(input?.value || "");
  });
}

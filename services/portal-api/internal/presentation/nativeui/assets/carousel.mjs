export function enhanceCarousel(root) {
  const slides = [...root.querySelectorAll("[data-slide]")];
  if (slides.length < 2) return;

  const controls = root.querySelector("[data-hero-controls]");
  const previous = controls.querySelector("[data-hero-previous]");
  const next = controls.querySelector("[data-hero-next]");
  const toggle = controls.querySelector("[data-hero-toggle]");
  const pauseIcon = toggle?.querySelector("[data-icon-pause]");
  const playIcon = toggle?.querySelector("[data-icon-play]");
  const counter = controls.querySelector("[data-hero-counter]");
  const dots = [...controls.querySelectorAll("[data-slide-to]")];
  const fills = dots.map((dot) => dot.querySelector(".dot-fill"));
  const status = root.querySelector("[data-hero-status]");
  const reduced = matchMedia("(prefers-reduced-motion: reduce)");

  const DURATION = 6500;
  let index = 0;
  let elapsed = 0;
  let playing = !reduced.matches;
  let hoverPause = false;
  let inView = true;
  let lastTick = 0;
  let rafId = 0;
  let touchStart = null;
  controls.hidden = false;

  const pad = (value) => String(value).padStart(2, "0");
  const canAdvance = () => playing && !hoverPause && inView && !document.hidden && !reduced.matches;

  function renderProgress() {
    for (let i = 0; i < fills.length; i++) {
      const fill = fills[i];
      if (!fill) continue;
      if (i !== index) {
        fill.style.transform = "scaleX(0)";
      } else if (!playing || reduced.matches) {
        fill.style.transform = "scaleX(1)";
      } else {
        const ratio = Math.max(0, Math.min(1, elapsed / DURATION));
        fill.style.transform = `scaleX(${ratio.toFixed(4)})`;
      }
    }
  }

  function syncToggleUI() {
    if (pauseIcon) pauseIcon.hidden = !playing;
    if (playIcon) playIcon.hidden = playing;
    toggle?.setAttribute("aria-label", playing ? "Jeda putaran otomatis" : "Mulai putaran otomatis");
    toggle?.setAttribute("aria-pressed", String(!playing));
    root.toggleAttribute("data-paused", !canAdvance());
  }

  function show(target, announce) {
    index = (target + slides.length) % slides.length;
    elapsed = 0;
    lastTick = performance.now();
    for (const [position, slide] of slides.entries()) {
      const active = index === position;
      slide.toggleAttribute("data-active", active);
      slide.inert = !active;
      if (active) {
        slide.removeAttribute("aria-hidden");
        dots[position].setAttribute("aria-current", "true");
      } else {
        slide.setAttribute("aria-hidden", "true");
        dots[position].removeAttribute("aria-current");
      }
    }
    if (counter) counter.textContent = `${pad(index + 1)} / ${pad(slides.length)}`;
    if (announce && status) {
      status.textContent = `Sorotan ${index + 1} dari ${slides.length}. ${dots[index].getAttribute("aria-label")}`;
    }
    renderProgress();
  }

  function tick(now) {
    rafId = 0;
    if (!canAdvance()) {
      syncToggleUI();
      renderProgress();
      return;
    }
    if (lastTick > 0) {
      elapsed += Math.min(Math.max(0, now - lastTick), 100);
    }
    lastTick = now;
    if (elapsed >= DURATION) {
      show(index + 1, false);
    } else {
      renderProgress();
    }
    rafId = requestAnimationFrame(tick);
  }

  function resumeLoop() {
    syncToggleUI();
    renderProgress();
    if (!canAdvance()) {
      if (rafId) {
        cancelAnimationFrame(rafId);
        rafId = 0;
      }
      lastTick = 0;
      return;
    }
    if (!rafId) {
      lastTick = performance.now();
      rafId = requestAnimationFrame(tick);
    }
  }

  function jump(target) {
    show(target, true);
    resumeLoop();
  }

  function setPlaying(enabled) {
    playing = enabled;
    resumeLoop();
  }

  previous?.addEventListener("click", () => jump(index - 1));
  next?.addEventListener("click", () => jump(index + 1));
  toggle?.addEventListener("click", () => setPlaying(!playing));
  for (const [position, dot] of dots.entries()) {
    dot.addEventListener("click", () => jump(position));
  }

  // Pause gently ONLY when pointer hovers interactive controls or CTA buttons — never on the full 100vh backdrop.
  for (const target of [controls, ...root.querySelectorAll(".hero-actions")]) {
    target.addEventListener("pointerenter", (event) => {
      if (event.pointerType !== "mouse") return;
      hoverPause = true;
      resumeLoop();
    });
    target.addEventListener("pointerleave", (event) => {
      if (event.pointerType !== "mouse") return;
      hoverPause = false;
      resumeLoop();
    });
  }

  root.addEventListener("keydown", (event) => {
    if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
    event.preventDefault();
    jump(index + (event.key === "ArrowRight" ? 1 : -1));
    dots[index].focus();
  });

  root.addEventListener("touchstart", (event) => {
    const touch = event.touches[0];
    touchStart = event.touches.length === 1 ? [touch.clientX, touch.clientY] : null;
  }, {passive: true});

  root.addEventListener("touchend", (event) => {
    if (!touchStart || slides[index].contains(document.activeElement)) return;
    const touch = event.changedTouches[0];
    const dx = touch.clientX - touchStart[0];
    const dy = touch.clientY - touchStart[1];
    touchStart = null;
    if (Math.abs(dx) > 56 && Math.abs(dx) > 1.4 * Math.abs(dy)) {
      jump(index + (dx < 0 ? 1 : -1));
    }
  }, {passive: true});

  if ("IntersectionObserver" in window) {
    new IntersectionObserver(([entry]) => {
      inView = entry.intersectionRatio >= 0.2;
      resumeLoop();
    }, {threshold: 0.2}).observe(root);
  }

  reduced.addEventListener("change", () => {
    if (reduced.matches) playing = false;
    resumeLoop();
  });
  document.addEventListener("visibilitychange", resumeLoop);

  show(0, false);
  resumeLoop();
}
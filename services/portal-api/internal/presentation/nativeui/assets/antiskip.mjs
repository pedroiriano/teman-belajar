// Anti-Skip Materi & Video Guard (Native UI — Strict CSP, Zero External Dependencies)
export function enhanceAntiSkip(toast) {
  const csrf = document.querySelector('meta[name="tb-csrf"]')?.content || "";

  // 1. Video Anti-Skip Guard (Forward-Seek Lock + Max 1.5x Playback + Server Heartbeat)
  for (const video of document.querySelectorAll("video[data-antiskip-video]")) {
    const targetType = video.dataset.targetType || "gallery_video";
    const targetId = video.dataset.targetId || "";
    const statusEl = video.closest("[data-antiskip-host]")?.querySelector("[data-antiskip-status]");
    let maxVerified = Number(video.dataset.verifiedSecond || "0") || 0;
    let lastHeartbeatAt = 0;

    const renderStatus = (ratio, completed, note) => {
      if (!statusEl) return;
      const pct = Math.min(100, Math.round((ratio || 0) * 100));
      statusEl.textContent = completed
        ? `Anti-Skip Terverifikasi (${pct}% · Selesai)`
        : note || `Anti-Skip Aktif · Progres tonton terverifikasi ${pct}% (minimal 90%)`;
    };

    if (targetId && csrf) {
      fetch(`/api/media-progress/${encodeURIComponent(targetType)}/${encodeURIComponent(targetId)}`, {
        headers: {Accept: "application/json"},
      })
        .then((res) => (res.ok ? res.json() : null))
        .then((data) => {
          if (!data) return;
          if (typeof data.max_verified_second === "number" && data.max_verified_second > maxVerified) {
            maxVerified = data.max_verified_second;
          }
          renderStatus(data.verified_ratio, data.completed);
        })
        .catch(() => {});
    }

    const sendHeartbeat = (force = false) => {
      if (!targetId || !csrf || !video.duration || Number.isNaN(video.duration)) return;
      const now = Date.now();
      if (!force && now - lastHeartbeatAt < 8000) return;
      lastHeartbeatAt = now;
      fetch("/api/media-progress/heartbeat", {
        method: "POST",
        headers: {"Content-Type": "application/json", "X-CSRF-Token": csrf},
        body: JSON.stringify({
          target_type: targetType,
          target_id: targetId,
          position_seconds: video.currentTime,
          duration_seconds: video.duration,
          playback_rate: video.playbackRate || 1,
        }),
      })
        .then((res) => (res.ok ? res.json() : null))
        .then((data) => {
          if (!data) return;
          if (typeof data.max_verified_second === "number") {
            maxVerified = Math.max(maxVerified, data.max_verified_second);
          }
          if (data.clamped && video.currentTime > maxVerified + 2) {
            video.currentTime = maxVerified;
            toast?.(data.message || "Anti-Skip: lanjutkan menonton dari posisi terakhir terverifikasi.");
          }
          renderStatus(data.verified_ratio, data.completed, data.message);
        })
        .catch(() => {});
    };

    video.addEventListener("ratechange", () => {
      if (video.playbackRate > 1.5) {
        video.playbackRate = 1.5;
        toast?.("Anti-Skip: kecepatan pemutaran dibatasi maksimal 1,5x.");
      }
    });

    video.addEventListener("seeking", () => {
      if (video.currentTime > maxVerified + 2.5) {
        video.currentTime = maxVerified;
        toast?.("Anti-Skip Aktif: tidak dapat melompati bagian video yang belum ditonton.");
      }
    });

    video.addEventListener("timeupdate", () => {
      if (video.seeking) return;
      if (video.currentTime <= maxVerified + 2.5 && video.currentTime > maxVerified) {
        maxVerified = video.currentTime;
      } else if (video.currentTime > maxVerified + 3.5) {
        video.currentTime = maxVerified;
        return;
      }
      if (video.duration > 0) {
        renderStatus(maxVerified / video.duration, maxVerified / video.duration >= 0.9);
      }
      sendHeartbeat(false);
    });

    video.addEventListener("ended", () => sendHeartbeat(true));
  }

  // 2. Microlearning Reading-Time Anti-Skip Guard
  for (const form of document.querySelectorAll("form[data-antiskip-read-form]")) {
    const minSeconds = Math.max(5, Number(form.dataset.minSeconds || "15"));
    const btn = form.querySelector("button[type='submit']");
    const hint = form.querySelector("[data-antiskip-timer]");
    if (!btn || btn.dataset.alreadyDone === "true") continue;
    let remaining = minSeconds;
    const origLabel = btn.textContent;
    btn.disabled = true;
    const tick = () => {
      if (remaining <= 0) {
        btn.disabled = false;
        btn.textContent = origLabel;
        if (hint) hint.textContent = "Durasi baca minimum terpenuhi — Anda dapat menandai selesai.";
        return;
      }
      btn.textContent = `Tunggu ${remaining} dtk…`;
      if (hint) hint.textContent = `Anti-Skip Materi: pelajari konten minimal ${remaining} detik lagi.`;
      remaining -= 1;
      setTimeout(tick, 1000);
    };
    tick();
  }
}

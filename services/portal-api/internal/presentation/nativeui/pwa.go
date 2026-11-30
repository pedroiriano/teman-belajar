package nativeui

import (
	"encoding/json"
	"net/http"
)

type pwaIcon struct {
	Src     string `json:"src"`
	Sizes   string `json:"sizes"`
	Type    string `json:"type"`
	Purpose string `json:"purpose"`
}

type webAppManifest struct {
	Name            string    `json:"name"`
	ShortName       string    `json:"short_name"`
	Description     string    `json:"description"`
	StartURL        string    `json:"start_url"`
	Scope           string    `json:"scope"`
	Display         string    `json:"display"`
	BackgroundColor string    `json:"background_color"`
	ThemeColor      string    `json:"theme_color"`
	Lang            string    `json:"lang"`
	Icons           []pwaIcon `json:"icons"`
}

func (s *site) manifestWebApp(w http.ResponseWriter, _ *http.Request) {
	icons := []pwaIcon{
		{Src: "/assets/app-icon-192.png", Sizes: "192x192", Type: "image/png", Purpose: "any"},
		{Src: "/assets/app-icon.png", Sizes: "512x512", Type: "image/png", Purpose: "any"},
		{Src: "/assets/app-icon.png", Sizes: "512x512", Type: "image/png", Purpose: "maskable"},
	}
	manifest := webAppManifest{
		Name:            "Teman Belajar",
		ShortName:       "Teman Belajar",
		Description:     "Platform Pengalaman Belajar Digital (LXP + Moodle LMS + KMS) Teman Belajar.",
		StartURL:        "/",
		Scope:           "/",
		Display:         "standalone",
		BackgroundColor: "#f8fafc",
		ThemeColor:      "#0f766e",
		Lang:            "id",
		Icons:           icons,
	}
	if s.auth.AdminMode {
		manifest.Name = "Admin Teman Belajar"
		manifest.ShortName = "Admin TB"
		manifest.Description = "Ruang kerja operasional administrasi & kurasi Teman Belajar."
		manifest.StartURL = "/admin"
		manifest.ThemeColor = "#0ea5e9"
	}
	w.Header().Set("Content-Type", "application/manifest+json; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(manifest)
}

const nativeServiceWorkerScript = `const CACHE_NAME = "teman-belajar-native-static-v8";
const STATIC_ASSETS = [
  "/assets/ui.css?v=20261128f",
  "/assets/visual.css?v=20261128f",
  "/assets/theme.js?v=20261128f",
  "/assets/ui.mjs?v=20261128f",
  "/assets/assistant.mjs?v=20261130b",
  "/assets/antiskip.mjs?v=20261128f",
  "/assets/table.mjs",
  "/assets/choices.mjs",
  "/assets/carousel.mjs",
  "/assets/logo.png",
  "/assets/app-icon-192.png",
  "/assets/app-icon.png"
];

self.addEventListener("install", (event) => {
  event.waitUntil(
    caches.open(CACHE_NAME).then((cache) => cache.addAll(STATIC_ASSETS)).then(() => self.skipWaiting())
  );
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches.keys()
      .then((keys) => Promise.all(keys.filter((k) => k !== CACHE_NAME).map((k) => caches.delete(k))))
      .then(() => self.clients.claim())
  );
});

self.addEventListener("fetch", (event) => {
  const req = event.request;
  if (req.method !== "GET") return;
  const url = new URL(req.url);
  if (url.origin !== self.location.origin) return;

  // Network-first with offline cache fallback for static assets so deployments take effect immediately
  if (url.pathname.startsWith("/assets/")) {
    event.respondWith(
      fetch(req)
        .then((res) => {
          if (res.ok) {
            const copy = res.clone();
            caches.open(CACHE_NAME).then((c) => c.put(req, copy));
          }
          return res;
        })
        .catch(() => caches.match(req))
    );
    return;
  }

  if (req.mode === "navigate") {
    const retryHref = url.pathname.startsWith("/admin") ? "/admin" : "/";
    const bodyClass = url.pathname.startsWith("/admin") ? "admin" : "portal";
    event.respondWith(
      fetch(req).catch(() => new Response(
        '<!doctype html><html lang="id"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Sedang Luring · Teman Belajar</title><link rel="stylesheet" href="/assets/ui.css"></head><body class="' + bodyClass + '"><main class="wrap"><section class="panel"><h1>Koneksi internet terputus</h1><p>Halaman Teman Belajar memerlukan jaringan aktif agar data terbaru dan sesi Anda tetap sinkron. Draf formulir yang sedang Anda ketik tetap aman tersimpan secara lokal di perangkat ini.</p><p><a class="button button-primary" href="' + retryHref + '">Coba Muat Ulang</a></p></section></main></body></html>',
        { status: 503, headers: { "Content-Type": "text/html; charset=utf-8" } }
      ))
    );
  }
});
`

func (s *site) serviceWorkerJS(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Service-Worker-Allowed", "/")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(nativeServiceWorkerScript))
}

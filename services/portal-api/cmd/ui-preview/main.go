package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"teman-belajar-api/internal/presentation/nativeui"
)

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func main() {
	address := flag.String("addr", "127.0.0.1:3110", "Alamat preview loopback")
	api := flag.String("api", "", "Origin API Publik opsional")
	portal := flag.String("portal", "http://localhost:3100", "Origin Portal yang aktif")
	admin := flag.String("admin", "http://localhost:3101", "Origin Admin yang aktif")
	allowContainerBind := flag.Bool("allow-container-bind", false, "Izinkan bind 0.0.0.0 khusus di dalam container Docker yang dipublikasikan lewat 127.0.0.1")
	mode := flag.String("mode", envOr("TB_NATIVE_MODE", "portal"), "Mode layanan: portal atau admin")
	healthcheck := flag.Bool("healthcheck", false, "Jalankan pemeriksaan /healthz terhadap -addr lalu keluar")
	flag.Parse()

	if *healthcheck {
		client := &http.Client{Timeout: 3 * time.Second}
		res, err := client.Get("http://" + *address + "/healthz")
		if err != nil {
			log.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusOK {
			log.Fatalf("healthcheck gagal: HTTP %d", res.StatusCode)
		}
		return
	}

	host, _, err := net.SplitHostPort(*address)
	ip := net.ParseIP(host)
	if err != nil || ip == nil || (!ip.IsLoopback() && !(*allowContainerBind && ip.IsUnspecified())) {
		log.Fatal("Alamat preview harus berupa IP loopback dan port (atau 0.0.0.0 dengan -allow-container-bind di Docker)")
	}
	adminMode := strings.EqualFold(strings.TrimSpace(*mode), "admin")
	defaultClientID := "teman-belajar-web"
	if adminMode {
		defaultClientID = "teman-belajar-admin"
	}
	authCfg := nativeui.AuthConfig{
		PublicOrigin:      envOr("TB_NATIVE_PUBLIC_ORIGIN", ""),
		IssuerBrowserURL:  envOr("TB_NATIVE_OIDC_ISSUER_BROWSER", ""),
		IssuerInternalURL: envOr("TB_NATIVE_OIDC_ISSUER_INTERNAL", ""),
		ClientID:          envOr("TB_NATIVE_OIDC_CLIENT_ID", defaultClientID),
		ClientSecret:      strings.TrimSpace(os.Getenv("TB_NATIVE_OIDC_CLIENT_SECRET")),
		MoodleURL:         envOr("TB_MOODLE_URL", "http://localhost:8182"),
		AdminMode:         adminMode,
	}
	handler, err := nativeui.NewWithAuth(*api, *portal, *admin, authCfg)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr: *address, Handler: handler, ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 15 * time.Second, WriteTimeout: 120 * time.Second, IdleTimeout: 60 * time.Second,
	}
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		log.Printf("Menerima sinyal %v, menghentikan Native UI secara anggun...", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Native UI shutdown error: %v", err)
		}
	}()
	log.Printf("Native UI Teman Belajar tersedia di http://%s (mode=%s OIDC_BFF=%v)", *address, *mode, authCfg.Enabled())
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	log.Println("Native UI stopped gracefully")
}

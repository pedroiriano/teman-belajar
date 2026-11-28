package redis

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func startMockRESPServer(t *testing.T) (string, func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	store := map[string]string{}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				r := bufio.NewReader(c)
				for {
					head, err := r.ReadString('\n')
					if err != nil {
						return
					}
					head = strings.TrimSpace(head)
					if !strings.HasPrefix(head, "*") {
						return
					}
					n, _ := strconv.Atoi(head[1:])
					args := make([]string, 0, n)
					for i := 0; i < n; i++ {
						szLine, err := r.ReadString('\n')
						if err != nil {
							return
						}
						sz, _ := strconv.Atoi(strings.TrimSpace(szLine[1:]))
						buf := make([]byte, sz+2)
						if _, err := io.ReadFull(r, buf); err != nil {
							return
						}
						args = append(args, string(buf[:sz]))
					}
					cmd := strings.ToUpper(args[0])
					switch cmd {
					case "PING":
						_, _ = c.Write([]byte("+PONG\r\n"))
					case "GET":
						mu.Lock()
						v, ok := store[args[1]]
						mu.Unlock()
						if !ok {
							_, _ = c.Write([]byte("$-1\r\n"))
						} else {
							_, _ = fmt.Fprintf(c, "$%d\r\n%s\r\n", len(v), v)
						}
					case "SET":
						mu.Lock()
						store[args[1]] = args[2]
						mu.Unlock()
						_, _ = c.Write([]byte("+OK\r\n"))
					case "INCR":
						mu.Lock()
						cur, _ := strconv.Atoi(store[args[1]])
						cur++
						store[args[1]] = strconv.Itoa(cur)
						mu.Unlock()
						_, _ = fmt.Fprintf(c, ":%d\r\n", cur)
					default:
						_, _ = c.Write([]byte("+OK\r\n"))
					}
				}
			}(conn)
		}
	}()
	return "redis://" + ln.Addr().String() + "/0", func() { _ = ln.Close() }
}

func TestRedisReadThroughCacheHitMissAndEpochInvalidation(t *testing.T) {
	url, stop := startMockRESPServer(t)
	defer stop()

	client, err := NewFromURL(url)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Ping(context.Background()); err != nil {
		t.Fatalf("ping failed: %v", err)
	}

	calls := 0
	backend := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusOK)
			return
		}
		calls++
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"calls":%d}`, calls)
	})
	wrapped := PublicReadThroughCache(client, 30*time.Second, nil)(backend)

	// 1st GET -> MISS
	rec1 := httptest.NewRecorder()
	wrapped.ServeHTTP(rec1, httptest.NewRequest(http.MethodGet, "/api/v1/knowledge?page=1", nil))
	if rec1.Header().Get("X-Cache") != "MISS" || !strings.Contains(rec1.Body.String(), `"calls":1`) {
		t.Fatalf("expected MISS with calls=1, got %s %s", rec1.Header().Get("X-Cache"), rec1.Body.String())
	}

	// 2nd GET -> HIT (backend not called again)
	rec2 := httptest.NewRecorder()
	wrapped.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/api/v1/knowledge?page=1", nil))
	if rec2.Header().Get("X-Cache") != "HIT" || !strings.Contains(rec2.Body.String(), `"calls":1`) {
		t.Fatalf("expected HIT with calls=1, got %s %s", rec2.Header().Get("X-Cache"), rec2.Body.String())
	}

	// Admin mutation bumps epoch -> next GET is MISS with fresh calls=2
	recMut := httptest.NewRecorder()
	wrapped.ServeHTTP(recMut, httptest.NewRequest(http.MethodPost, "/api/v1/admin/knowledge", nil))
	rec3 := httptest.NewRecorder()
	wrapped.ServeHTTP(rec3, httptest.NewRequest(http.MethodGet, "/api/v1/knowledge?page=1", nil))
	if rec3.Header().Get("X-Cache") != "MISS" || !strings.Contains(rec3.Body.String(), `"calls":2`) {
		t.Fatalf("expected MISS after admin mutation with calls=2, got %s %s", rec3.Header().Get("X-Cache"), rec3.Body.String())
	}
}

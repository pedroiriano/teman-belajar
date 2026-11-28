package redis

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Client is a lightweight, zero-dependency RESP2 Redis client designed for
// read-through caching and fast graceful degradation.
type Client struct {
	addr     string
	password string
	db       int
	dialer   net.Dialer
	mu       sync.Mutex
	pool     []net.Conn
	maxPool  int
}

// NewFromURL parses a standard redis://[:password@]host:port[/db] URL.
// Returns nil, nil when rawURL is empty so callers can run seamlessly without Redis.
func NewFromURL(rawURL string) (*Client, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return nil, nil
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid REDIS_URL: %w", err)
	}
	host := u.Host
	if host == "" {
		return nil, errors.New("empty Redis host")
	}
	if !strings.Contains(host, ":") {
		host += ":6379"
	}
	var password string
	if u.User != nil {
		password, _ = u.User.Password()
	}
	dbNum := 0
	if p := strings.TrimPrefix(u.Path, "/"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed >= 0 {
			dbNum = parsed
		}
	}
	return &Client{
		addr:     host,
		password: password,
		db:       dbNum,
		dialer:   net.Dialer{Timeout: 800 * time.Millisecond},
		maxPool:  8,
	}, nil
}

func (c *Client) getConn(ctx context.Context) (net.Conn, error) {
	c.mu.Lock()
	if n := len(c.pool); n > 0 {
		conn := c.pool[n-1]
		c.pool = c.pool[:n-1]
		c.mu.Unlock()
		return conn, nil
	}
	c.mu.Unlock()

	conn, err := c.dialer.DialContext(ctx, "tcp", c.addr)
	if err != nil {
		return nil, err
	}
	if c.password != "" {
		if _, _, err := execRESP(ctx, conn, "AUTH", c.password); err != nil {
			_ = conn.Close()
			return nil, err
		}
	}
	if c.db > 0 {
		if _, _, err := execRESP(ctx, conn, "SELECT", strconv.Itoa(c.db)); err != nil {
			_ = conn.Close()
			return nil, err
		}
	}
	return conn, nil
}

func (c *Client) putConn(conn net.Conn, healthy bool) {
	if !healthy {
		_ = conn.Close()
		return
	}
	c.mu.Lock()
	if len(c.pool) < c.maxPool {
		c.pool = append(c.pool, conn)
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()
	_ = conn.Close()
}

func (c *Client) do(ctx context.Context, args ...string) ([]byte, bool, error) {
	if c == nil {
		return nil, false, errors.New("redis client disabled")
	}
	conn, err := c.getConn(ctx)
	if err != nil {
		return nil, false, err
	}
	val, found, err := execRESP(ctx, conn, args...)
	if err != nil {
		c.putConn(conn, false)
		return nil, false, err
	}
	c.putConn(conn, true)
	return val, found, nil
}

func (c *Client) Ping(ctx context.Context) error {
	_, _, err := c.do(ctx, "PING")
	return err
}

func (c *Client) Get(ctx context.Context, key string) ([]byte, bool, error) {
	return c.do(ctx, "GET", key)
}

func (c *Client) SetEX(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	secs := int(ttl.Seconds())
	if secs < 1 {
		secs = 1
	}
	_, _, err := c.do(ctx, "SET", key, string(value), "EX", strconv.Itoa(secs))
	return err
}

func (c *Client) Incr(ctx context.Context, key string) (int64, error) {
	val, _, err := c.do(ctx, "INCR", key)
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(strings.TrimSpace(string(val)), 10, 64)
}

func execRESP(ctx context.Context, conn net.Conn, args ...string) ([]byte, bool, error) {
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(800 * time.Millisecond)
	}
	_ = conn.SetDeadline(deadline)

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "*%d\r\n", len(args))
	for _, a := range args {
		fmt.Fprintf(&buf, "$%d\r\n%s\r\n", len(a), a)
	}
	if _, err := conn.Write(buf.Bytes()); err != nil {
		return nil, false, err
	}
	r := bufio.NewReader(conn)
	line, err := r.ReadString('\n')
	if err != nil {
		return nil, false, err
	}
	line = strings.TrimRight(line, "\r\n")
	if len(line) == 0 {
		return nil, false, errors.New("empty RESP reply")
	}
	switch line[0] {
	case '+', ':':
		return []byte(line[1:]), true, nil
	case '-':
		return nil, false, errors.New("redis error: " + line[1:])
	case '$':
		n, err := strconv.Atoi(line[1:])
		if err != nil {
			return nil, false, err
		}
		if n < 0 {
			return nil, false, nil // Nil bulk string (cache miss)
		}
		if n > 4<<20 {
			return nil, false, errors.New("redis payload too large")
		}
		data := make([]byte, n+2)
		if _, err := io.ReadFull(r, data); err != nil {
			return nil, false, err
		}
		return data[:n], true, nil
	default:
		return nil, false, errors.New("unsupported RESP reply type")
	}
}

var cacheablePublicPrefixes = []string{
	"/api/v1/banners",
	"/api/v1/platform-configuration",
	"/api/v1/discovery/",
	"/api/v1/training-programs",
	"/api/v1/microlearning",
	"/api/v1/learning-paths",
	"/api/v1/public/webinars",
	"/api/v1/knowledge",
	"/api/v1/news",
	"/api/v1/announcements",
	"/api/v1/faqs",
	"/api/v1/media-collections",
}

func isCacheablePublicGET(r *http.Request) bool {
	if r.Method != http.MethodGet {
		return false
	}
	if r.Header.Get("Authorization") != "" {
		return false
	}
	p := r.URL.Path
	for _, pref := range cacheablePublicPrefixes {
		if strings.HasPrefix(p, pref) {
			return true
		}
	}
	return false
}

type captureWriter struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
	capped bool
}

func (cw *captureWriter) WriteHeader(code int) {
	cw.status = code
	cw.ResponseWriter.WriteHeader(code)
}

func (cw *captureWriter) Write(b []byte) (int, error) {
	if cw.status == 0 {
		cw.status = http.StatusOK
	}
	if !cw.capped {
		if cw.body.Len()+len(b) <= 512<<10 {
			_, _ = cw.body.Write(b)
		} else {
			cw.capped = true
		}
	}
	return cw.ResponseWriter.Write(b)
}

// PublicReadThroughCache caches anonymous public catalog/editorial GET JSON
// responses in Redis using a generation epoch key that automatically bumps on
// any successful /api/v1/admin/* mutation so published changes are visible
// immediately without stale reads.
func PublicReadThroughCache(client *Client, ttl time.Duration, onEvent func(hit bool)) func(http.Handler) http.Handler {
	const epochKey = "tb:cache:pub:epoch"
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	return func(next http.Handler) http.Handler {
		if client == nil {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Any admin mutation invalidates the public read-through epoch upon success.
			if r.Method != http.MethodGet && r.Method != http.MethodHead && strings.HasPrefix(r.URL.Path, "/api/v1/admin/") {
				cw := &captureWriter{ResponseWriter: w, status: http.StatusOK}
				next.ServeHTTP(cw, r)
				if cw.status >= 200 && cw.status < 300 {
					cctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
					_, _ = client.Incr(cctx, epochKey)
					cancel()
				}
				return
			}
			if !isCacheablePublicGET(r) {
				next.ServeHTTP(w, r)
				return
			}
			cctx, cancel := context.WithTimeout(r.Context(), 250*time.Millisecond)
			epoch := "0"
			if ev, found, err := client.Get(cctx, epochKey); err == nil && found && len(ev) > 0 {
				epoch = string(ev)
			}
			h := sha256.Sum256([]byte(r.URL.RequestURI()))
			key := "tb:pub:" + epoch + ":" + hex.EncodeToString(h[:12])
			cached, hit, err := client.Get(cctx, key)
			cancel()

			if err == nil && hit && len(cached) > 0 {
				if onEvent != nil {
					onEvent(true)
				}
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-Cache", "HIT")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(cached)
				return
			}
			if onEvent != nil {
				onEvent(false)
			}
			w.Header().Set("X-Cache", "MISS")
			cw := &captureWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(cw, r)
			if cw.status == http.StatusOK && !cw.capped && cw.body.Len() > 0 && strings.Contains(w.Header().Get("Content-Type"), "application/json") {
				sctx, scancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
				_ = client.SetEX(sctx, key, cw.body.Bytes(), ttl)
				scancel()
			}
		})
	}
}

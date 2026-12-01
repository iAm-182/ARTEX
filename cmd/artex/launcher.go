package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/Autumn-27/artex/selfupdate"
)

// loadDotEnvFile reads KEY=VALUE pairs from path and sets any variable not
// already present in the process environment. Missing files are ignored.
func loadDotEnvFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		k := strings.TrimSpace(line[:eq])
		v := strings.TrimSpace(line[eq+1:])
		if len(v) >= 2 && ((v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'')) {
			v = v[1 : len(v)-1]
		}
		if k == "" || v == "" {
			continue
		}
		if _, exists := os.LookupEnv(k); !exists {
			_ = os.Setenv(k, v)
		}
	}
}

// dashboardURL converts a listen address (e.g. "127.0.0.1:8787", ":8787",
// "0.0.0.0:8790", "[::1]:8787") into a local browser URL pointing straight at
// the ARTEX dashboard.
func dashboardURL(listenAddr string) string {
	host, port, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return "http://127.0.0.1:8787/dashboard"
	}
	switch strings.TrimSpace(host) {
	case "", "0.0.0.0", "::", "*":
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port) + "/dashboard"
}

// probeArtexRunning reports whether an existing ARTEX server is already
// answering on addr by checking GET /api/auth/status for the {"initialized":...}
// JSON contract. Unrelated services on the same port (e.g. CrackSentinel)
// return false.
func probeArtexRunning(addr string) bool {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	u := "http://" + net.JoinHostPort(host, port) + "/api/auth/status"
	client := &http.Client{Timeout: 800 * time.Millisecond}
	resp, err := client.Get(u)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusServiceUnavailable {
		return false
	}
	var payload map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return false
	}
	if _, ok := payload["initialized"]; ok {
		return true
	}
	// 503 while DB is momentarily unavailable still carries ARTEX's error message.
	if msg, ok := payload["error"].(string); ok && strings.Contains(msg, "Data source") {
		return true
	}
	return false
}

// portAvailable reports whether addr can currently be bound for TCP listening.
func portAvailable(addr string) bool {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

// findFreeLoopbackPort scans [startPort, endPort] on host (default 127.0.0.1)
// and returns the first address that is free and distinct from exclude.
func findFreeLoopbackPort(host string, startPort, endPort int, exclude string) (string, bool) {
	if host == "" {
		host = "127.0.0.1"
	}
	for p := startPort; p <= endPort; p++ {
		cand := net.JoinHostPort(host, strconv.Itoa(p))
		if cand == exclude {
			continue
		}
		if portAvailable(cand) {
			return cand, true
		}
	}
	return "", false
}

// resolveLaunchAddrs checks whether the target HTTP/proxy ports are free.
// On Windows interactive launches when -addr was not passed explicitly:
//   - if ARTEX is already running on addr, alreadyRunning is true so the
//     caller can focus/open its dashboard and exit cleanly;
//   - if another app (such as CrackSentinel) holds addr, it switches cleanly to
//     a free port in 8790..8850 without disturbing the other process.
func resolveLaunchAddrs(addr string, addrExplicit bool, proxy string, proxyExplicit bool, autoSwitch bool) (resolvedAddr, resolvedProxy string, alreadyRunning bool) {
	resolvedAddr = addr
	resolvedProxy = proxy
	if !autoSwitch {
		return resolvedAddr, resolvedProxy, false
	}

	if !portAvailable(addr) {
		if probeArtexRunning(addr) {
			return addr, proxy, true
		}
		if !addrExplicit {
			host, _, err := net.SplitHostPort(addr)
			if err != nil || host == "" {
				host = "127.0.0.1"
			}
			if free, ok := findFreeLoopbackPort(host, 8790, 8850, ""); ok {
				log.Printf("[launcher] %s is in use by another application; switched ARTEX to %s", addr, free)
				resolvedAddr = free
			}
		}
	}

	if resolvedProxy != "" && !proxyExplicit && (resolvedProxy == resolvedAddr || !portAvailable(resolvedProxy)) {
		host, portStr, err := net.SplitHostPort(resolvedAddr)
		if err != nil || host == "" {
			host = "127.0.0.1"
		}
		start := 8791
		if p, err := strconv.Atoi(portStr); err == nil {
			start = p + 1
		}
		if free, ok := findFreeLoopbackPort(host, start, 8860, resolvedAddr); ok {
			log.Printf("[launcher] proxy %s unavailable; switched recording proxy to %s", resolvedProxy, free)
			resolvedProxy = free
		}
	}

	return resolvedAddr, resolvedProxy, false
}

// shouldAutoOpenBrowser reports whether artex should launch the local browser
// automatically on startup. Enabled by default on Windows interactive runs and
// disabled on servers, CI, Docker, smoke tests, relaunches, or with -no-browser.
func shouldAutoOpenBrowser(noBrowserFlag bool) bool {
	if runtime.GOOS != "windows" || noBrowserFlag {
		return false
	}
	if selfupdate.InDocker() {
		return false
	}
	for _, key := range []string{"ARTEX_NO_BROWSER", "ARTEX_RELAUNCHED", "ARTEX_SELFUPDATE_SMOKE", "CI"} {
		v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
		if v != "" && v != "0" && v != "false" && v != "no" && v != "off" {
			return false
		}
	}
	return true
}

func envOrDefault(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func buildLocalPGDSN(user, pass, port, db string) string {
	return fmt.Sprintf("postgres://%s:%s@127.0.0.1:%s/%s?sslmode=disable", user, pass, port, db)
}

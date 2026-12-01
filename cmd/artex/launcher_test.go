package main

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLoadDotEnvFileRespectsExistingEnv(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	content := "# comment\nARTEX_TEST_FOO=from-file\nARTEX_TEST_BAR=\"quoted-val\"\nexport ARTEX_TEST_EXISTING=file-value\n"
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ARTEX_TEST_EXISTING", "already-set")
	os.Unsetenv("ARTEX_TEST_FOO")
	os.Unsetenv("ARTEX_TEST_BAR")
	t.Cleanup(func() {
		os.Unsetenv("ARTEX_TEST_FOO")
		os.Unsetenv("ARTEX_TEST_BAR")
	})

	loadDotEnvFile(envPath)

	if got := os.Getenv("ARTEX_TEST_FOO"); got != "from-file" {
		t.Errorf("ARTEX_TEST_FOO=%q, want from-file", got)
	}
	if got := os.Getenv("ARTEX_TEST_BAR"); got != "quoted-val" {
		t.Errorf("ARTEX_TEST_BAR=%q, want quoted-val", got)
	}
	if got := os.Getenv("ARTEX_TEST_EXISTING"); got != "already-set" {
		t.Errorf("ARTEX_TEST_EXISTING=%q, want already-set", got)
	}
}

func TestDashboardURL(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"127.0.0.1:8787", "http://127.0.0.1:8787/dashboard"},
		{"0.0.0.0:8790", "http://127.0.0.1:8790/dashboard"},
		{":8791", "http://127.0.0.1:8791/dashboard"},
		{"[::1]:8787", "http://[::1]:8787/dashboard"},
	} {
		if got := dashboardURL(tc.in); got != tc.want {
			t.Errorf("dashboardURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestProbeArtexRunningAndResolveLaunchAddrs(t *testing.T) {
	// Fake ARTEX listener answering /api/auth/status with {"initialized":true}.
	artexSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/auth/status" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprint(w, `{"initialized":true}`)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer artexSrv.Close()
	artexAddr := artexSrv.Listener.Addr().String()

	if !probeArtexRunning(artexAddr) {
		t.Fatalf("probeArtexRunning(%s) = false, want true", artexAddr)
	}
	gotAddr, _, already := resolveLaunchAddrs(artexAddr, false, "", false, true)
	if !already || gotAddr != artexAddr {
		t.Fatalf("resolveLaunchAddrs(artex) = (%q, already=%v), want (%q, true)", gotAddr, already, artexAddr)
	}

	// Unrelated non-ARTEX listener (like CrackSentinel) on a busy port must NOT
	// be mistaken for ARTEX and must cause automatic fallback to a free port.
	otherSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprint(w, "<html>CrackSentinel</html>")
	}))
	defer otherSrv.Close()
	otherAddr := otherSrv.Listener.Addr().String()

	if probeArtexRunning(otherAddr) {
		t.Fatalf("probeArtexRunning(%s) = true for non-ARTEX service, want false", otherAddr)
	}
	switchedAddr, switchedProxy, already := resolveLaunchAddrs(otherAddr, false, otherAddr, false, true)
	if already {
		t.Fatal("expected alreadyRunning=false for non-ARTEX port holder")
	}
	if switchedAddr == otherAddr {
		t.Fatalf("expected auto-switch away from busy non-ARTEX addr %s", otherAddr)
	}
	if switchedProxy == otherAddr || switchedProxy == switchedAddr {
		t.Fatalf("expected proxy %s to avoid collision with busy %s and switched %s", switchedProxy, otherAddr, switchedAddr)
	}
	// Verify switchedAddr is actually bindable.
	ln, err := net.Listen("tcp", switchedAddr)
	if err != nil {
		t.Fatalf("switched addr %s is not bindable: %v", switchedAddr, err)
	}
	_ = ln.Close()
}

func TestShouldAutoOpenBrowserSuppression(t *testing.T) {
	if shouldAutoOpenBrowser(true) {
		t.Error("shouldAutoOpenBrowser(noBrowser=true) must be false")
	}
	t.Setenv("ARTEX_NO_BROWSER", "1")
	if shouldAutoOpenBrowser(false) {
		t.Error("shouldAutoOpenBrowser with ARTEX_NO_BROWSER=1 must be false")
	}
	t.Setenv("ARTEX_NO_BROWSER", "")
	t.Setenv("ARTEX_RELAUNCHED", "1")
	if shouldAutoOpenBrowser(false) {
		t.Error("shouldAutoOpenBrowser with ARTEX_RELAUNCHED=1 must be false")
	}
	t.Setenv("ARTEX_RELAUNCHED", "")
	t.Setenv("CI", "true")
	if shouldAutoOpenBrowser(false) {
		t.Error("shouldAutoOpenBrowser with CI=true must be false")
	}
	if runtime.GOOS != "windows" {
		t.Setenv("CI", "")
		if shouldAutoOpenBrowser(false) {
			t.Error("shouldAutoOpenBrowser must be false off Windows")
		}
	}
}

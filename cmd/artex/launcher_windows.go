//go:build windows

package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/Autumn-27/artex/config"
)

const isWindowsDesktop = true

// prepareDesktopLaunch makes double-clicking artex.exe work out of the box on
// Windows: loads .env beside the binary, defaults ARTEX_JWT_KEY_DIR to keys/
// next to artex.exe, and auto-connects (or starts via Docker) the local
// artex-pg PostgreSQL container when neither ARTEX_PG_DSN nor config.json is set.
func prepareDesktopLaunch() {
	if os.Getenv("ARTEX_SELFUPDATE_SMOKE") != "" {
		return
	}
	base := config.BaseDir()
	loadDotEnvFile(filepath.Join(base, ".env"))

	// Keep key location aligned with start-artex.bat (keys/ beside artex.exe).
	if strings.TrimSpace(os.Getenv("ARTEX_JWT_KEY_DIR")) == "" {
		keysDir := filepath.Join(base, "keys")
		if err := os.MkdirAll(keysDir, 0o700); err == nil {
			_ = os.Setenv("ARTEX_JWT_KEY_DIR", keysDir)
		}
	}

	// If ARTEX_PG_DSN or config.json already supplies a DSN, respect it as-is.
	if _, _, err := config.PostgresDSN(); err == nil {
		return
	}

	// Otherwise assemble the standard local PostgreSQL DSN from .env / defaults.
	user := envOrDefault("POSTGRES_USER", "artex")
	pass := envOrDefault("POSTGRES_PASSWORD", "artexpw")
	dbName := envOrDefault("POSTGRES_DB", "artex")
	pgPort := envOrDefault("PGPORT", "5433")
	pgName := envOrDefault("PGNAME", "artex-pg")
	pgVol := envOrDefault("PGVOL", "artex-pg-data")

	// Fast-path: if PostgreSQL is already accepting TCP connections on pgPort
	// (or default 5432), connect immediately without invoking the docker CLI.
	if tcpReady("127.0.0.1:"+pgPort, 500*time.Millisecond) {
		_ = os.Setenv("ARTEX_PG_DSN", buildLocalPGDSN(user, pass, pgPort, dbName))
		log.Printf("[launcher] detected local PostgreSQL on 127.0.0.1:%s", pgPort)
		return
	}
	if pgPort != "5432" && tcpReady("127.0.0.1:5432", 300*time.Millisecond) {
		_ = os.Setenv("ARTEX_PG_DSN", buildLocalPGDSN(user, pass, "5432", dbName))
		log.Printf("[launcher] detected local PostgreSQL on 127.0.0.1:5432")
		return
	}

	// Try starting/creating the Docker PostgreSQL container with a bounded timeout
	// so a stalled Docker Desktop pipe never hangs startup forever.
	if dockerPath, err := exec.LookPath("docker"); err == nil {
		log.Printf("[launcher] PostgreSQL not listening on 127.0.0.1:%s; starting Docker container %s...", pgPort, pgName)
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := exec.CommandContext(ctx, dockerPath, "start", pgName).Run(); err != nil {
			runCtx, runCancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer runCancel()
			_ = exec.CommandContext(
				runCtx, dockerPath, "run", "-d",
				"--name", pgName,
				"-v", pgVol+":/var/lib/postgresql/data",
				"-e", "POSTGRES_USER="+user,
				"-e", "POSTGRES_PASSWORD="+pass,
				"-e", "POSTGRES_DB="+dbName,
				"-p", pgPort+":5432",
				"postgres:16-alpine",
			).Run()
		}
		deadline := time.Now().Add(12 * time.Second)
		for time.Now().Before(deadline) {
			if tcpReady("127.0.0.1:"+pgPort, 500*time.Millisecond) {
				break
			}
			time.Sleep(500 * time.Millisecond)
		}
	}

	_ = os.Setenv("ARTEX_PG_DSN", buildLocalPGDSN(user, pass, pgPort, dbName))
}

func tcpReady(addr string, timeout time.Duration) bool {
	c, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return false
	}
	_ = c.Close()
	return true
}

// openDashboardBrowser opens url in the user's default Windows browser without
// flashing a command prompt window.
func openDashboardBrowser(u string) {
	cmd := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", u)
	if err := cmd.Start(); err != nil {
		log.Printf("[launcher] could not open browser automatically (%v); open %s manually", err, u)
		return
	}
	log.Printf("[launcher] opened dashboard in browser: %s", u)
}

// scheduleSelfRelaunch re-launches artex.exe after exit code 75 when the user
// started artex.exe directly by double-clicking (outside start.bat/start-artex.bat).
func scheduleSelfRelaunch(args []string) {
	if os.Getenv("ARTEX_SUPERVISED") != "" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	var quotedArgs []string
	for _, a := range args {
		quotedArgs = append(quotedArgs, `"`+strings.ReplaceAll(a, `"`, `\"`)+`"`)
	}
	cmdline := fmt.Sprintf(`timeout /t 1 /nobreak >nul & start "" "%s" %s`, exe, strings.Join(quotedArgs, " "))
	cmd := exec.Command("cmd.exe", "/C", cmdline)
	cmd.Env = append(os.Environ(), "ARTEX_RELAUNCHED=1")
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	if err := cmd.Start(); err != nil {
		log.Printf("[launcher] failed to schedule self-relaunch: %v", err)
	}
}

var (
	kernel32DLL            = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleProcList = kernel32DLL.NewProc("GetConsoleProcessList")
)

// launchedFromExplorer reports whether this process owns its console window
// alone (the Windows Explorer double-click case).
func launchedFromExplorer() bool {
	var pids [4]uint32
	n, _, _ := procGetConsoleProcList.Call(uintptr(unsafe.Pointer(&pids[0])), uintptr(len(pids)))
	return n == 1
}

// pauseOnOwnConsoleIfError keeps an Explorer-spawned console window open on
// startup failure so the operator can read the error message before it closes.
func pauseOnOwnConsoleIfError(exitCode int) {
	if exitCode == 0 || exitCode == 75 || os.Getenv("CI") != "" || os.Getenv("ARTEX_SELFUPDATE_SMOKE") != "" {
		return
	}
	if !launchedFromExplorer() {
		return
	}
	fmt.Fprintln(os.Stderr, "\nARTEX failed to start (check PostgreSQL / Docker Desktop). Press Enter to close...")
	_, _ = bufio.NewReader(os.Stdin).ReadBytes('\n')
}

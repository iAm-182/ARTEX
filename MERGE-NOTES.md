# ARTEX — merged & hardened build (`iAm-182/ARTEX`, v0.7.0 base + extras)

This repository combines the `v0.7.0` codebase with the operator's Indonesian UI localization, in-app one-click self-update, Windows launcher hardening, and backend stability fixes:

- Upstream base: `v0.7.0` (PostgreSQL, multi-LLM worker rotation, recording MITM proxy + SOCKS5/UDP + tampering hooks, S3 encrypted archive, i18n framework, interception gate, CLI/HTTP hardening).
- Operator additions (`iAm-182/ARTEX`):
  1. **Complete Bahasa Indonesia UI locale** — `web/src/i18n/locales/id.json` (2,738 keys, 100% parity with `tr.json` and `zh-CN.json`, registered in `web/src/i18n/index.ts`, verified by `npm run test:i18n`).
  2. **In-app one-click self-update** — `selfupdate/` (GitHub release lookup for `iAm-182/ARTEX`, `SHA256SUMS` verification, `-h` smoke test, atomic binary swap, rollback after 3 consecutive failed starts) + `server/update.go` (`/api/update/check|apply|stream|rollback`) + `web/src/app/(main)/system/settings/_components/update-card.tsx`, unified with `server/update_check.go` and `main-content.tsx`.
  3. **Exit-75 guardian launchers & Windows hardening** — `start.sh`, `start.bat`, and `start-artex.bat` immediately relaunch on `selfupdate.ExitRestart` (exit code `75`), load `.env` overrides, persist PostgreSQL via `-v artex-pg-data:/var/lib/postgresql/data`, wait for `/api/health` before opening the browser, and protect other local services on port `8787` (only terminating stale `artex.exe` and auto-switching to a free port such as `8790` when another app owns `8787`). `stop.bat` terminates only `artex.exe` + `artex-pg`.
  4. **Backend security & shutdown hardening**:
     - `/api/update/stream`, `/api/logs/stream`, and `/api/exploration/activity/stream` now exit immediately on server lifecycle shutdown (`s.shutdownCh()`), preventing 10-second `http.Server.Shutdown` timeouts that returned exit code `1` instead of `75` during updates.
     - `/api/update/stream` now enforces `sessionOK` authentication at connect and re-validates on every broadcast/heartbeat so password changes immediately revoke open update streams.
     - `UpdateCard` restart polling uses `api.health()` (`cache: "no-store"` with `Authorization: Bearer`) so Bearer-authenticated sessions receive `version` and reload automatically.
     - `GET /api/workspace/list` filters out `workspacePathDenied` internal directories (`traffic/_ca`, `traffic/_index`, `traffic/_blobs`).
     - `cors` middleware allows `PATCH` and `Authorization` in preflight responses for cross-origin Bearer API clients.
     - `run-build.bat` / `run.bat` strip symbols (`-trimpath -ldflags "-s -w -buildid= -X main.version=..."`), check `robocopy` errors (`errorlevel 8`), and redirect Go/temp build caches into the workspace instead of `C:\`.

## Runtime

ARTEX requires **PostgreSQL** and an **LLM endpoint**. Release binaries embed the static frontend with `-tags embedui`.

### Windows one-click run

```bat
start-artex.bat    :: starts Docker/PostgreSQL (artex-pg-data), supervises artex.exe, opens browser
stop.bat           :: stops artex.exe and artex-pg without touching unrelated apps
run-build.bat      :: rebuilds Next.js static export + embedded artex.exe (pass --skip-web for Go-only)
run.bat            :: builds if needed and runs artex.exe directly against ARTEX_PG_DSN
```

On first launch the one-time setup token is printed to stderr; open `/setup` and enter it. On Windows agent UID/GID privilege drop is unsupported, so start with default flags (do **not** pass `-exec-uid 0`).

## Notes / caveats

- Tag and publish a GitHub release on `iAm-182/ARTEX` (using `.github/workflows/release.yml`, which attaches `SHA256SUMS` + platform zips via `build.sh`) to enable live one-click updates. Without a published release, `/api/update/check` reports no releases found (expected).
- Windows release zips packaged by `build.sh` include `artex.exe`, `start.bat`, `start-artex.bat`, `stop.bat`, `skills/`, `config.example.json`, and `README.md`.

"use client";

import * as React from "react";

import {
  CheckCircle2Icon,
  DownloadIcon,
  ExternalLinkIcon,
  RefreshCwIcon,
  RotateCcwIcon,
  TriangleAlertIcon,
} from "lucide-react";
import { toast } from "sonner";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Progress } from "@/components/ui/progress";
import { t } from "@/i18n";
import { api, sseUrl } from "@/lib/api";
import type { UpdateCheck, UpdateProgress } from "@/lib/types";

/** Maximum wait for the updated process to come back after staged -> swap -> boot. */
const RESTART_TIMEOUT_MS = 180_000;

function humanSize(n?: number): string {
  if (!n || n <= 0) return "";
  const units = ["B", "KB", "MB", "GB"];
  let v = n;
  let i = 0;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i++;
  }
  return `${v.toFixed(i === 0 ? 0 : 1)} ${units[i]}`;
}

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

export function UpdateCard() {
  const [info, setInfo] = React.useState<UpdateCheck | null>(null);
  const [checking, setChecking] = React.useState(true);
  const [progress, setProgress] = React.useState<UpdateProgress | null>(null);
  const [restarting, setRestarting] = React.useState(false);
  const [busy, setBusy] = React.useState(false);

  const check = React.useCallback((quiet = false) => {
    setChecking(true);
    api
      .checkUpdate(!quiet)
      .then((r) => {
        setInfo(r);
        if (!quiet) {
          if (r.error) toast.error(t("Failed to check for updates: {error}", { error: r.error }));
          else if (r.has_update) toast.success(t("New version available: {version}", { version: r.latest ?? "" }));
          else if (r.comparable) toast.success(t("Already up to date"));
        }
      })
      .catch((e) => {
        if (!quiet) toast.error(t("Failed to check for updates: {error}", { error: (e as Error).message }));
      })
      .finally(() => setChecking(false));
  }, []);

  React.useEffect(() => {
    check(true);
  }, [check]);

  const waitForNewVersion = React.useCallback(async (fromVersion: string) => {
    setRestarting(true);
    const deadline = Date.now() + RESTART_TIMEOUT_MS;
    while (Date.now() < deadline) {
      await sleep(2000);
      try {
        const j = await api.health();
        if (j.version && j.version !== fromVersion) {
          toast.success(t("Updated to {version}; reloading page...", { version: j.version }));
          await sleep(800);
          window.location.reload();
          return;
        }
      } catch {
        // Connection refused during the restart window is expected.
      }
    }
    setRestarting(false);
    toast.error(
      t(
        "Timed out waiting for restart. Check backend logs or make sure ARTEX was launched via start-artex.bat / start.bat / start.sh.",
      ),
    );
  }, []);

  const openStream = React.useCallback(
    (fromVersion: string) => {
      const es = new EventSource(sseUrl("/api/update/stream"));
      es.onmessage = (ev) => {
        let p: UpdateProgress;
        try {
          p = JSON.parse(ev.data) as UpdateProgress;
        } catch {
          return;
        }
        setProgress(p);
        if (p.phase === "failed") {
          es.close();
          setBusy(false);
          toast.error(t("Update failed: {error}", { error: p.error || p.message }));
          return;
        }
        if (p.phase === "staged") {
          es.close();
          void waitForNewVersion(fromVersion);
        }
      };
      es.onerror = () => {
        es.close();
      };
      return es;
    },
    [waitForNewVersion],
  );

  const doUpdate = () => {
    if (!info) return;
    const from = info.current;
    const dockerNote =
      info.mode === "docker"
        ? `\n\n${t(
            "Note: in Docker, in-place update replaces only the ARTEX binary and not tools inside the image (playwright/nmap). If the new release requires updated tools, use docker compose pull instead.",
          )}`
        : "";
    const ok = window.confirm(
      `${t("Update to {version} now?", { version: info.latest ?? "" })}\n\n${t(
        "The server will restart and any running tasks will be interrupted.",
      )}${dockerNote}`,
    );
    if (!ok) return;

    setBusy(true);
    setProgress({ phase: "downloading", percent: 0, message: t("Preparing...") });
    const es = openStream(from);
    api.applyUpdate().catch((e) => {
      es.close();
      setBusy(false);
      setProgress(null);
      toast.error(t("Failed to start update: {error}", { error: (e as Error).message }));
    });
  };

  const doRollback = () => {
    if (!info) return;
    const ok = window.confirm(
      `${t("Roll back to the previous version?")}\n\n${t(
        "The server will restart and any running tasks will be interrupted.",
      )}\n${t(
        "Note: database schema changes are not rolled back; an older binary may not understand data written by the newer version.",
      )}`,
    );
    if (!ok) return;
    const from = info.current;
    setBusy(true);
    api
      .rollbackUpdate()
      .then(() => {
        toast.success(t("Switched back to previous version; restarting..."));
        void waitForNewVersion(from);
      })
      .catch((e) => {
        setBusy(false);
        toast.error(t("Rollback failed: {error}", { error: (e as Error).message }));
      });
  };

  const phase = progress?.phase;
  const showProgress = busy || restarting;
  const downloading = !restarting && phase === "downloading";
  const pct = downloading ? Math.max(progress?.percent ?? 0, 0) : 100;

  return (
    <Card className="mb-4 break-inside-avoid md:mb-6">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base">
          <DownloadIcon className="size-4" />
          {t("Version & updates")}
        </CardTitle>
        <CardDescription>
          {t("Check and install new releases from GitHub. Updating restarts the server and interrupts running tasks.")}
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="flex flex-wrap items-center gap-2 text-sm">
          <span className="text-muted-foreground">{t("Current version")}</span>
          <Badge variant="secondary" className="font-mono">
            {info?.current ?? "…"}
          </Badge>
          {info && (
            <>
              <Badge variant="outline" className="font-mono">
                {info.os}/{info.arch}
              </Badge>
              <Badge variant="outline">{info.mode === "docker" ? "Docker" : t("Standalone binary")}</Badge>
            </>
          )}
          {info?.latest && (
            <>
              <span className="text-muted-foreground">{t("Latest version")}</span>
              <Badge variant={info.has_update ? "default" : "secondary"} className="font-mono">
                {info.latest}
              </Badge>
            </>
          )}
          {info?.html_url && (
            <a
              href={info.html_url}
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1 text-xs text-muted-foreground underline-offset-4 hover:underline"
            >
              {t("Release notes")} <ExternalLinkIcon className="size-3" />
            </a>
          )}
        </div>

        {info?.boot_notice && (
          <p className="flex items-start gap-2 rounded-md border border-amber-500/40 bg-amber-500/10 p-2 text-xs text-amber-700 dark:text-amber-400">
            <TriangleAlertIcon className="mt-0.5 size-3.5 shrink-0" />
            {info.boot_notice}
          </p>
        )}

        {info?.error && (
          <p className="flex items-start gap-2 rounded-md border border-destructive/40 bg-destructive/10 p-2 text-xs text-destructive">
            <TriangleAlertIcon className="mt-0.5 size-3.5 shrink-0" />
            {t("Unable to reach GitHub: {error}. You can configure a global proxy above and retry.", {
              error: info.error,
            })}
          </p>
        )}

        {info && !info.comparable && info.reason && <p className="text-xs text-muted-foreground">{info.reason}</p>}

        {info?.has_update && info.asset_available === false && (
          <p className="flex items-start gap-2 rounded-md border border-destructive/40 bg-destructive/10 p-2 text-xs text-destructive">
            <TriangleAlertIcon className="mt-0.5 size-3.5 shrink-0" />
            {t("{version} has no package for {os}/{arch} (missing {asset}); automatic update is unavailable.", {
              version: info.latest ?? "",
              os: info.os,
              arch: info.arch,
              asset: info.asset ?? "",
            })}
          </p>
        )}

        {info?.has_update && info.asset_available !== false && (
          <p className="text-xs text-muted-foreground">
            {t(
              "Will download {asset}{size}, verify SHA-256, and run a smoke test before swapping. Current version is kept if anything fails.",
              {
                asset: info.asset ?? "",
                size: info.size ? ` (${humanSize(info.size)})` : "",
              },
            )}
          </p>
        )}

        {info && !info.has_update && info.comparable && !info.error && (
          <p className="flex items-center gap-2 text-xs text-muted-foreground">
            <CheckCircle2Icon className="size-3.5 text-emerald-600" />
            {t("You are running the latest version.")}
          </p>
        )}

        {info?.mode === "docker" && info.has_update && (
          <p className="text-xs text-muted-foreground">
            {t(
              "In Docker, in-place update replaces only the binary and resets on container rebuild. For a full image upgrade, run docker compose pull artex && docker compose up -d artex.",
            )}
          </p>
        )}

        {showProgress && (
          <div className="space-y-1.5">
            <Progress value={pct} className={downloading ? undefined : "animate-pulse"} />
            <p className="text-xs text-muted-foreground">
              {restarting
                ? t("Applying new version and restarting, please wait (the page will reload automatically)...")
                : progress?.message}
            </p>
          </div>
        )}

        <div className="flex flex-wrap gap-2">
          <Button variant="outline" size="sm" onClick={() => check(false)} disabled={checking || busy || restarting}>
            <RefreshCwIcon className={checking ? "size-4 animate-spin" : "size-4"} />
            {t("Check for updates")}
          </Button>
          <Button
            size="sm"
            onClick={doUpdate}
            disabled={busy || restarting || !info?.has_update || info?.asset_available === false}
          >
            <DownloadIcon className="size-4" />
            {info?.has_update ? t("Update to {version}", { version: info.latest ?? "" }) : t("Update now")}
          </Button>
          {info?.has_backup && (
            <Button variant="ghost" size="sm" onClick={doRollback} disabled={busy || restarting}>
              <RotateCcwIcon className="size-4" />
              {t("Roll back to previous version")}
            </Button>
          )}
        </div>

        <p className="text-xs text-muted-foreground">
          {t(
            "One-click update relies on the supervisor script to relaunch ARTEX. Start ARTEX via start-artex.bat / start.bat (Windows) or start.sh (Linux/macOS); launching the binary directly will not auto-restart.",
          )}
        </p>
      </CardContent>
    </Card>
  );
}

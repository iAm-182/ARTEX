// Centralised status → color/label semantics, reused across the whole app.
// Spec §8.3: 意图 / 覆盖 / 任务 / 严重度 each have a consistent color set.

export type Tone = "neutral" | "blue" | "green" | "amber" | "red" | "rose" | "violet" | "slate";

export const toneClasses: Record<Tone, string> = {
  neutral: "bg-muted text-muted-foreground border-transparent",
  blue: "bg-blue-500/15 text-blue-600 dark:text-blue-400 border-blue-500/20",
  green: "bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border-emerald-500/20",
  amber: "bg-amber-500/15 text-amber-600 dark:text-amber-400 border-amber-500/20",
  red: "bg-red-500/15 text-red-600 dark:text-red-400 border-red-500/20",
  // rose 用作「严重」——实心高强调,视觉上明显高于「高危」的软红描边。
  rose: "bg-rose-600 text-white border-rose-600 dark:bg-rose-600 dark:text-white",
  violet: "bg-violet-500/15 text-violet-600 dark:text-violet-400 border-violet-500/20",
  slate: "bg-slate-500/15 text-slate-600 dark:text-slate-400 border-slate-500/20",
};

export const toneDot: Record<Tone, string> = {
  neutral: "bg-muted-foreground",
  blue: "bg-blue-500",
  green: "bg-emerald-500",
  amber: "bg-amber-500",
  red: "bg-red-500",
  rose: "bg-white",
  violet: "bg-violet-500",
  slate: "bg-slate-500",
};

interface StatusMeta {
  label: string;
  tone: Tone;
}

const intent: Record<string, StatusMeta> = {
  open: { label: "Menunggu diambil", tone: "slate" },
  running: { label: "Sedang berjalan", tone: "blue" },
  paused: { label: "Dijeda", tone: "amber" },
  done: { label: "Selesai", tone: "green" },
  // blocked = 模型/API/网络故障重试用尽，这条意图基本没真正探成（非目标拦截）。
  blocked: { label: "Error saat berjalan", tone: "red" },
  // exhausted = 达到步数/时间预算被中途掐断、只写回部分结果（非方向已探尽）。
  exhausted: { label: "Anggaran habis", tone: "violet" },
  // stopped = 历史软删除状态（保留,历史数据）。
  stopped: { label: "Dihentikan", tone: "slate" },
  // deleted = 用户假删除了该意图（保留节点与血缘，删除原因见 delete_reason 字段）。
  deleted: { label: "Dihapus", tone: "slate" },
};

const task: Record<string, StatusMeta> = {
  created: { label: "Dibuat", tone: "slate" },
  queued: { label: "Mengantre", tone: "amber" },
  running: { label: "Berjalan", tone: "blue" },
  paused: { label: "Dijeda", tone: "amber" },
  done: { label: "Selesai", tone: "green" },
  failed: { label: "Gagal", tone: "red" },
  timeout: { label: "Kedaluwarsa", tone: "amber" },
};

const severity: Record<string, StatusMeta> = {
  critical: { label: "Kritis", tone: "rose" },
  high: { label: "Tinggi", tone: "red" },
  medium: { label: "Sedang", tone: "amber" },
  low: { label: "Rendah", tone: "slate" },
};

const finding: Record<string, StatusMeta> = {
  pending: { label: "Menunggu", tone: "amber" },
  in_progress: { label: "Diproses", tone: "blue" },
  confirmed: { label: "Terkonfirmasi", tone: "red" },
  resolved: { label: "Terselesaikan", tone: "green" },
  fixed: { label: "已修复", tone: "green" },
  false_positive: { label: "Positif palsu", tone: "slate" },
  ignored: { label: "Diabaikan", tone: "neutral" },
  duplicate: { label: "Duplikat", tone: "neutral" },
  risk_accepted: { label: "Risiko diterima", tone: "violet" },
};

const engine: Record<string, StatusMeta> = {
  exploring: { label: "Menjelajah", tone: "blue" },
  paused: { label: "Dijeda", tone: "amber" },
  stalled: { label: "Macet", tone: "red" },
  idle: { label: "Menganggur", tone: "neutral" },
};

const goal: Record<string, StatusMeta> = {
  open: { label: "Berlangsung", tone: "blue" },
  met: { label: "Tercapai", tone: "green" },
  abandoned: { label: "Dibatalkan", tone: "slate" },
};

const audit: Record<string, StatusMeta> = {
  allow: { label: "Diizinkan", tone: "green" },
  block: { label: "Diblokir", tone: "red" },
};

const node: Record<string, StatusMeta> = {
  observed: { label: "Teramati", tone: "slate" },
  confirmed: { label: "Terkonfirmasi", tone: "green" },
  tombstoned: { label: "Dihapus", tone: "neutral" },
};

// 推送投递状态。sending 用 blue 而不是 amber：它不是「有问题」，
// 而是「已被领取、正在发」，与 pending 的等待语义要能区分开。
const delivery: Record<string, StatusMeta> = {
  pending: { label: "Menunggu dikirim", tone: "amber" },
  sending: { label: "Sedang dikirim", tone: "blue" },
  sent: { label: "Terkirim", tone: "green" },
  failed: { label: "Gagal", tone: "red" },
  skipped: { label: "Dilewati", tone: "neutral" },
};

const maps = {
  intent,
  task,
  severity,
  finding,
  engine,
  goal,
  audit,
  node,
  delivery,
} as const;

export type StatusDomain = keyof typeof maps;

export function statusMeta(domain: StatusDomain, key: string): StatusMeta {
  return maps[domain][key] ?? { label: key, tone: "neutral" };
}

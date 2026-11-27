import type { NewAssetType } from "@/lib/types";

const ASSET_TYPE_LABELS: Record<NewAssetType, string> = {
  app: "Aplikasi",
  endpoint: "Antarmuka",
  ip: "IP",
  root_domain: "Domain utama",
  service: "Layanan",
  subdomain: "Subdomain",
};

const TASK_ASSET_SOURCE_LABELS: Record<string, string> = {
  agent: "Agent Temuan",
  anchor: "Anchor papan tulis",
  api: "Aset API",
  company: "Terkait Perusahaan",
  legacy: "Terkait Riwayat",
  manual: "Bergabung kerja orang",
  system: "Terkait Sistem",
  task: "Inisialisasi Tugas",
};

export function taskAssetTypeLabel(type: NewAssetType): string {
  return ASSET_TYPE_LABELS[type];
}

export function taskAssetSourceLabel(source: string): string {
  return TASK_ASSET_SOURCE_LABELS[source] ?? source;
}

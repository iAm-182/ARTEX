# TERJEMAHAN ARTEX ke Bahasa Indonesia — Glosarium & Inventaris

> **Status: SELESAI — diterapkan, di-build, dan berjalan (2026-11-25).**
> User mengonfirmasi eksplisit 2026-11-25 18:36 WIB ("iyaa yakin").
> Diterapkan ke `~/workspace/github-repos/ARTEX-id/` (copy dari `ARTEX-work`,
> pristine tidak disentuh), frontend di-build (`npm run build:static`) +
> binary Go di-build (`-tags embedui`), binary lama di-backup ke
> `~/artex/artex.bak-v0315`, server di-restart, health `{"ok":true}`.
> File ini disalin ke `~/workspace/github-repos/ARTEX-id/TERJEMAHAN-ID.md`.
> Peta terjemahan lengkap (per literal): `ARTEX-id/TRANSLATION-MAP.json`
> (4328 literal, 5307 kemunculan; 3303 kemunculan = 62,2% diterjemahkan).

- Sumber: `~/workspace/github-repos/ARTEX-work/` (mirror iAm-182/ARTEX, v0.3.15, HEAD `e6ec569`)
- Skala repo: 187 file frontend (`web/src`, TS/TSX) + 327 file backend Go
- Yang sudah dibaca penuh: `navigation/sidebar/sidebar-items.ts`, `lib/status.ts`,
  `app/(auth)/login/page.tsx`, `app/(auth)/setup/page.tsx`, `server/auth.go`
- Yang baru disampel: `app/(main)/dashboard/page.tsx` (120 dari ~1200 baris)
- String terinventarisasi detail: **~135 string** (lihat hitungan per seksi di bawah)

## Aturan terjemahan

- **Tetap (tidak diterjemahkan):** URL/route (`/dashboard`, `/function/tasks`),
  nama field API/JSON, identifier kode, kata ganti nama (ARTEX, LLM, MCP, Skill,
  Agent, IP, URL, JSON), istilah teknis tanpa padanan Indonesia yang jelas
  (mis. `token`, `webhook`, `SSE`).
- **Diterjemahkan:** semua label, tombol, pesan error, dan status yang dilihat user.
- Istilah yang dipakai konsisten: 密码 → **kata sandi** (bukan "password"),
  任务 → **tugas**, 发现 → **temuan**, 流量 → **lalu lintas**, 拦截 → **intersepsi**
  (lihat catatan di bawah — "blokir" dipertimbangkan, tapi "intersepsi" lebih
  tepat karena ada mode tanya/izin), 审批 → **persetujuan**.

## 1. Navigasi sidebar (23 string)

Grup dan menu dari `web/src/navigation/sidebar/sidebar-items.ts`.

| Asli | Indonesia |
|---|---|
| 功能 (grup) | Fitur |
| 仪表盘 | Dasbor |
| 对话 | Obrolan |
| 任务 | Tugas |
| 发现 | Temuan |
| 流量 | Lalu Lintas |
| 工具执行 | Eksekusi Perintah |
| LLM 录制 | Rekaman LLM |
| 资产 | Aset |
| 资产同步 | Sinkronisasi Aset |
| 工作空间 | Ruang Kerja |
| 系统 (grup) | Sistem |
| LLM | LLM |
| Agent | Agen |
| MCP | MCP |
| Skill | Skill |
| 工具 | Perkakas |
| 通知推送 | Notifikasi |
| 拦截规则 | Aturan Intersepsi |
| 资产拦截 | Intersepsi Aset |
| 审批记录 | Riwayat Persetujuan |
| 日志 | Log |
| 系统配置 | Pengaturan Sistem |

## 2. Label status (46 label, 9 domain) — `web/src/lib/status.ts`

### Intent (niat)

| Asli | Indonesia |
|---|---|
| 待领 (open) | Menunggu diambil |
| 执行中 (running) | Sedang berjalan |
| 已暂停 (paused) | Dijeda |
| 已完成 (done) | Selesai |
| 执行出错 (blocked) | Error saat berjalan |
| 预算耗尽 (exhausted) | Anggaran habis |
| 已停止 (stopped) | Dihentikan |
| 已删除 (deleted) | Dihapus |

### Tugas (task)

| Asli | Indonesia |
|---|---|
| 已创建 (created) | Dibuat |
| 排队中 (queued) | Mengantre |
| 运行中 (running) | Berjalan |
| 已暂停 (paused) | Dijeda |
| 已完成 (done) | Selesai |
| 失败 (failed) | Gagal |
| 已超时 (timeout) | Kedaluwarsa |

### Tingkat keparahan (severity)

| Asli | Indonesia |
|---|---|
| 严重 (critical) | Kritis |
| 高危 (high) | Tinggi |
| 中危 (medium) | Sedang |
| 低危 (low) | Rendah |

### Temuan (finding)

| Asli | Indonesia |
|---|---|
| 待处理 (pending) | Menunggu |
| 处理中 (in_progress) | Diproses |
| 已确认 (confirmed) | Terkonfirmasi |
| 已处理 (resolved) | Terselesaikan |
| 已修复 (fixed) | Diperbaiki |
| 误报 (false_positive) | Positif palsu |
| 忽略 (ignored) | Diabaikan |
| 重复 (duplicate) | Duplikat |
| 风险接受 (risk_accepted) | Risiko diterima |

### Mesin (engine)

| Asli | Indonesia |
|---|---|
| 探索中 (exploring) | Menjelajah |
| 已暂停 (paused) | Dijeda |
| 停滞 (stalled) | Macet |
| 空闲 (idle) | Menganggur |

### Tujuan (goal)

| Asli | Indonesia |
|---|---|
| 进行中 (open) | Berlangsung |
| 已达成 (met) | Tercapai |
| 已放弃 (abandoned) | Dibatalkan |

### Audit / simpul / pengiriman

| Asli | Indonesia |
|---|---|
| 放行 (audit: allow) | Diizinkan |
| 拦截 (audit: block) | Diblokir |
| 观测 (node: observed) | Teramati |
| 确认 (node: confirmed) | Terkonfirmasi |
| 废弃 (node: tombstoned) | Dihapus |
| 待发送 (delivery: pending) | Menunggu dikirim |
| 发送中 (delivery: sending) | Sedang dikirim |
| 已送达 (delivery: sent) | Terkirim |
| 失败 (delivery: failed) | Gagal |
| 已跳过 (delivery: skipped) | Dilewati |

## 3. Halaman login — `app/(auth)/login/page.tsx`

| Asli | Indonesia |
|---|---|
| 登录 | Masuk |
| 欢迎回来，请输入密码以继续使用 ARTEX | Selamat datang kembali, masukkan kata sandi untuk melanjutkan ke ARTEX |
| 用户名 | Nama pengguna |
| 密码 | Kata sandi |
| 请输入密码 | Masukkan kata sandi |
| 我已阅读并同意《使用须知》 | Saya sudah membaca dan menyetujui "Ketentuan Penggunaan" |
| 请先阅读并同意《使用须知》 | Baca dan setujui "Ketentuan Penggunaan" dulu |
| 用户名或密码错误 | Nama pengguna atau kata sandi salah |
| 无法连接到后端服务 | Tidak dapat terhubung ke layanan backend |
| 正在检查登录状态… | Memeriksa status login… |
| 登录中... | Masuk… |
| ARTEX 使用须知与免责声明 | Ketentuan Penggunaan & Penafian ARTEX |
| 版本 v1.0 · 生效日期 2026-09-18 · 请在登录前完整阅读以下全部条款 | Versi v1.0 · Berlaku sejak 2026-09-18 · Baca seluruh ketentuan ini sebelum masuk |
| 您已浏览全部条款 | Anda sudah membaca seluruh ketentuan |
| 请将条款滚动至底部后再确认 | Gulir ketentuan sampai bawah untuk mengonfirmasi |
| 我已阅读并同意全部条款 | Saya sudah membaca dan menyetujui seluruh ketentuan |

### Dialog ketentuan (8 pasal) — judul diterjemahkan, isi butuh tinjauan

Isi penuh 8 pasal ini adalah teks hukum berbahasa Mandarin (~1500 karakter).
Judul pasalnya sudah diterjemahkan di bawah; **isi tiap pasal belum diterjemahkan
di sini** — terjemahan hukum harus ditinjau user sebelum diterapkan, karena
perubahan redaksi bisa mengubah makna ketentuan.

| Pasal | Judul asli | Judul Indonesia |
|---|---|---|
| 1 | 第一条 · 定义与开源许可 | Pasal 1 · Definisi & Lisensi Open Source |
| 2 | 第二条 · 授权使用范围 | Pasal 2 · Ruang Lingkup Penggunaan yang Diizinkan |
| 3 | 第三条 · 禁止行为 | Pasal 3 · Perilaku yang Dilarang |
| 4 | 第四条 · 知识产权 | Pasal 4 · Hak Kekayaan Intelektual |
| 5 | 第五条 · 数据与隐私 | Pasal 5 · Data & Privasi |
| 6 | 第六条 · 合规与法律责任 | Pasal 6 · Kepatuhan & Tanggung Jawab Hukum |
| 7 | 第七条 · 免责声明与责任限制 | Pasal 7 · Penafian & Batasan Tanggung Jawab |
| 8 | 第八条 · 条款变更与最终解释 | Pasal 8 · Perubahan Ketentuan & Interpretasi Akhir |

## 4. Halaman setup (atur kata sandi pertama) — `app/(auth)/setup/page.tsx`

| Asli | Indonesia |
|---|---|
| 初始化密码 | Atur Kata Sandi |
| 首次使用 ARTEX，请为账户设置一个登录密码（至少 8 位） | Pertama kali memakai ARTEX, atur kata sandi login (minimal 8 karakter) |
| 新密码 | Kata sandi baru |
| 至少 8 位 | Minimal 8 karakter |
| 确认密码 | Konfirmasi kata sandi |
| 再次输入密码 | Masukkan lagi kata sandinya |
| 设置密码并登录 | Atur Kata Sandi & Masuk |
| 保存中... | Menyimpan… |
| 两次输入的密码不一致 | Kata sandi yang dimasukkan tidak sama |
| 密码长度至少 8 位 | Panjang kata sandi minimal 8 karakter |
| 初始化失败 | Gagal menginisialisasi |
| 无法确认初始化状态 | Tidak dapat memastikan status inisialisasi |
| 后端或数据库暂时不可用。为避免覆盖实例上已有的密码，初始化入口已临时关闭——请恢复服务后重试。 | Backend atau basis data sementara tidak tersedia. Untuk mencegah kata sandi yang sudah ada tertimpa, pendaftaran awal ditutup sementara — pulihkan layanan lalu coba lagi. |
| 重试 | Coba Lagi |

## 5. Dasbor (disampel) — `app/(main)/dashboard/page.tsx`

| Asli | Indonesia |
|---|---|
| 输入 (grafik) | Input |
| 输出 (grafik) | Output |
| 缓存读 (grafik) | Pembacaan cache |
| 根域名 | Domain utama |
| 子域名 | Subdomain |
| 应用 | Aplikasi |
| 服务 | Layanan |
| 端点 | Endpoint |
| Xs 前 / Xm 前 / Xh 前 / Xd 前 | Xs lalu / Xm lalu / Xj lalu / Xh lalu (format waktu relatif) |

Catatan: halaman dasbor (~1200 baris) belum dibaca penuh — judul seksi, label
kartu statistik, dan teks tombol di dalamnya masuk daftar susulan.

## 6. Pesan error backend (auth) — `server/auth.go`

| Asli | Indonesia |
|---|---|
| 未授权 | Tidak berwenang (belum login) |
| token 无效或已过期 | Token tidak valid atau sudah kedaluwarsa |
| 密码已设置 | Kata sandi sudah diatur |
| 密码不能为空 | Kata sandi tidak boleh kosong |
| 密码长度至少 %d 位 | Panjang kata sandi minimal %d karakter |
| 密码长度不能超过 %d 字节 | Panjang kata sandi maksimal %d byte |
| 密码加密失败 | Gagal mengenkripsi kata sandi |
| 保存失败 | Gagal menyimpan |
| token 生成失败 | Gagal membuat token |
| 请求格式错误 | Format permintaan salah |
| 新密码不能为空 | Kata sandi baru tidak boleh kosong |
| 密码未初始化，请先设置密码 | Kata sandi belum diatur, silakan atur dulu |
| 当前密码错误 | Kata sandi saat ini salah |
| 用户名或密码错误 | Nama pengguna atau kata sandi salah |
| 数据源暂时不可用，请稍后重试 | Sumber data sementara tidak tersedia, coba lagi nanti |

## 7. String yang terlihat di log — dari log server (belum dibaca dari file sumber)

| Asli | Indonesia | Catatan |
|---|---|---|
| 新建任务 | Tugas Baru | Tombol buat tugas; file sumbernya (`tasks/page.tsx`) belum dibaca |

## Yang SENGAJA tidak diterjemahkan

| Kategori | Alasan |
|---|---|
| URL/route (`/dashboard`, `/function/tasks`, dsb.) | Identifier; mengubahnya merusak bookmark, DB, dan SSE. Catatan: komentar di `nav-main.tsx` menyebut ada segmen route berbahasa Mandarin — route itu tetap tidak diubah. |
| Nama field API/JSON (`old_password`, `new_password`, dsb.) | Kontrak API; klien dan server harus sama. |
| Prompt sistem agen LLM (`agent/planner.go`, `agent/worker.go`, `agent/goals.go`, `agent/mainagent.go`) | Mengubah prompt bisa mengubah perilaku agen. Hanya diterjemahkan kalau user minta eksplisit, dan harus diuji ulang. |
| Komentar kode | Tidak terlihat user; opsional. |
| Template skill (`skills/api-recon`, `playwright-cli`, `scopesentry`) | Dokumen kerja agen; opsional, bukan UI. |
| Baris log server (`log.Printf`, mis. `[auth] 新 JWT key 已写入 …`) | Log operator; opsional. Bisa diterjemahkan belakangan kalau user mau. |
| Isi penuh 8 pasal ketentuan login | Teks hukum — butuh tinjauan user sebelum diterjemahkan (lihat §3). |

## Yang belum diinventarisasi (butuh kelanjutan)

- Halaman frontend lain (~180 file): tugas (list + detail + 10 tab), temuan
  (tabel + detail + lineage), obrolan, lalu lintas, eksekusi perintah, rekaman
  LLM, aset, sinkronisasi, ruang kerja, semua halaman sistem (LLM, agen, MCP,
  skill, perkakas, notifikasi, intersepsi, persetujuan, log, pengaturan), dan
  komponen `web/src/components/*`.
- Backend lain (~326 file Go): pesan error API di `server/*`, pesan tugas/
  intersepsi/notifikasi/laporan, dan string `traffic/`, `notify/`, `report/`,
  `evidence/`, `guard/`, `intercept/`.
- Estimasi: inventarisasi lengkap butuh ekstraksi string CJK terpola
  (script) + pembacaan file kunci — hanya bisa jalan setelah konfirmasi.

## Langkah lanjutan (setelah konfirmasi user)

1. Salin repo ke `~/workspace/github-repos/ARTEX-id/` (jangan ubah `ARTEX-work/`).
2. Terapkan terjemahan dari file ini ke file sumber (string literal saja).
3. Build frontend: `cd web && npm ci && npm run build:static`, salin `web/out`
   ke `server/webui/dist`.
4. Backup `~/artex/artex` → `~/artex/artex.bak-v0315`, lalu
   `CGO_ENABLED=0 go build -tags embedui -o ~/artex/artex ./cmd/artex`
   (env Go: `GOROOT=/home/hatch/go`, `GOPATH=/home/hatch/gopath`,
   `GOCACHE=/home/hatch/gocache`).
5. Restart via `~/artex/restart.sh`, cek `http://127.0.0.1:8787/api/health`
   → `{"ok":true}`, lalu spot-check string Indonesia di UI/API.
6. Pindahkan file ini ke `~/workspace/github-repos/ARTEX-id/TERJEMAHAN-ID.md`.

## Hasil penerapan (2026-11-25, v1 selesai)

- Literal: 4328 (4320 hasil ekstraksi + 8 judul pasal login yang ditambahkan manual).
- Diterjemahkan: 142 via glosarium/frasa manual + 2384 via komposer = 2526 literal,
  3303/5307 kemunculan (62,2%).
- Penggantian diterapkan ke kode: 2788 pada 152 file (Go + TS/TSX).
- Tidak diterjemahkan (sengaja): 1039 literal — prompt sistem agen LLM
  (`agent/`, `intercept/prompt.go`), SQL/data (`db/`), baris log `[xxx]`,
  template mock panjang, isi 8 pasal login (hanya 8 judul diterjemahkan:
  Pasal 1–8), file test (`*_test.go`, `*.test.ts*`).
- Belum diterjemahkan: 763 literal (mayoritas kemunculan 1x — string test,
  mock data, fragmen prompt agen, badan panjang); rinci di
  `TRANSLATION-MAP.json` (`conf: needs-manual`) dan `/tmp/untranslated.txt`.
- Keamanan penerapan: penggantian hanya di luar komentar (rentang komentar
  eksak dari parser TypeScript + go/parser), tidak di dalam string yang
  lebih panjang (aturan adjacency CJK), dan kutip CJK («» dsb.) jadi kutip
  kurawal “ ” supaya tidak merusak string `"..."`. Komentar tetap Mandarin.
- Build: frontend `npm run build:static` exit 0 (semua route statis);
  `server/webui/dist` 11 MB; binary Go `-tags embedui` 51.257.841 byte
  (lama 43.137.327 byte, tanpa UI embedded). Binary lama:
  `~/artex/artex.bak-v0315`.
- Server: PID baru, `http://127.0.0.1:8787/api/health` → `{"ok":true}`.
  UI Indonesia terverifikasi tersaji: chunk login mengandung
  "Masukkan kata sandi", "Nama pengguna atau kata sandi salah",
  "Pasal 1 · Definisi", "Tidak dapat terhubung ke layanan backend";
  `POST /api/auth/login` salah → `{"error":"Nama pengguna atau kata sandi salah"}`.
- Pristine `ARTEX-work/` tidak disentuh; v0.7.0 (`ARTEX-v070/`, server :8789)
  tidak disentuh. Tidak ada push GitHub, tidak ada LLM dikonfigurasi,
  tidak ada pentest dijalankan.
- Perkakas: `/tmp/lexicon.py`, `/tmp/lexicon2.py`, `/tmp/lexicon3.py`,
  `/tmp/compose_run.py` (komposer v2), `/tmp/apply_translations.py` (v3,
  comment-aware + adjacency + quote-aware), `/tmp/extract_comment_ranges.py`,
  `/tmp/comment_ranges_ts.js`, `/tmp/comment_ranges_go.go`,
  backup pra-terjemahan `/tmp/artex-id-pre-translation-backup.tar.gz`.

#!/usr/bin/env python3
"""Generate assets/artex.ico and cmd/artex/artex_windows_amd64.syso from web/src/app/icon.png.

Produces:
  1. Multi-resolution Windows ICO (16, 24, 32, 48, 64, 128, 256 px):
     - 16..64 px as 32-bit BGRA DIBs with AND masks (crisp in Explorer/taskbar at all DPIs)
     - 128 & 256 px as PNG-in-ICO (compact, full RGBA fidelity)
  2. Spec-compliant x86_64 COFF .syso (.rsrc section) embedding:
     - RT_ICON (type 3) + RT_GROUP_ICON (type 14, ID 1)
     - RT_VERSION (type 16, ID 1) with VS_VERSIONINFO metadata for artex.exe
"""

from __future__ import annotations

import io
import struct
import sys
from pathlib import Path
from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
SRC_PNG = ROOT / "web" / "src" / "app" / "icon.png"
OUT_ICO = ROOT / "assets" / "artex.ico"
OUT_SYSO = ROOT / "cmd" / "artex" / "artex_windows_amd64.syso"

SIZES = [16, 24, 32, 48, 64, 128, 256]


def encode_dib32(im: Image.Image) -> bytes:
    """Encode a square RGBA image as a Windows ICO 32-bit BGRA BITMAPINFOHEADER + XOR + AND masks."""
    w, h = im.size
    rgba = im.convert("RGBA")
    # BITMAPINFOHEADER (40 bytes): height is doubled to account for XOR + AND masks
    hdr = struct.pack(
        "<IIIHHIIIIII",
        40,          # biSize
        w,           # biWidth
        h * 2,       # biHeight (XOR + AND)
        1,           # biPlanes
        32,          # biBitCount
        0,           # biCompression (BI_RGB)
        w * h * 4,   # biSizeImage
        0, 0, 0, 0,  # XPels, YPels, ClrUsed, ClrImportant
    )
    # XOR mask: bottom-up BGRA rows
    pixels = rgba.load()
    xor_rows = bytearray()
    for y in range(h - 1, -1, -1):
        for x in range(w):
            r, g, b, a = pixels[x, y]
            xor_rows.extend((b, g, r, a))
    # AND mask: 1-bit bottom-up rows, padded to 4-byte boundary (1 where fully transparent)
    row_stride = ((w + 31) // 32) * 4
    and_rows = bytearray()
    for y in range(h - 1, -1, -1):
        row = bytearray(row_stride)
        for x in range(w):
            if pixels[x, y][3] == 0:
                row[x // 8] |= 0x80 >> (x % 8)
        and_rows.extend(row)
    return hdr + bytes(xor_rows) + bytes(and_rows)


def encode_png(im: Image.Image) -> bytes:
    buf = io.BytesIO()
    im.convert("RGBA").save(buf, format="PNG", optimize=True)
    return buf.getvalue()


def build_ico_entries(src: Path) -> list[tuple[int, bytes]]:
    base = Image.open(src).convert("RGBA")
    # Crop tight square centered if non-square
    w, h = base.size
    if w != h:
        side = min(w, h)
        left = (w - side) // 2
        top = (h - side) // 2
        base = base.crop((left, top, left + side, top + side))

    entries: list[tuple[int, bytes]] = []
    for sz in SIZES:
        resized = base.resize((sz, sz), Image.Resampling.LANCZOS)
        payload = encode_png(resized) if sz >= 128 else encode_dib32(resized)
        entries.append((sz, payload))
    return entries


def write_ico(entries: list[tuple[int, bytes]], dst: Path) -> None:
    dst.parent.mkdir(parents=True, exist_ok=True)
    count = len(entries)
    header = struct.pack("<HHH", 0, 1, count)
    dir_entries = bytearray()
    offset = 6 + count * 16
    blobs = bytearray()
    for sz, payload in entries:
        dim = 0 if sz >= 256 else sz
        dir_entries.extend(
            struct.pack(
                "<BBBBHHII",
                dim,          # bWidth
                dim,          # bHeight
                0,            # bColorCount
                0,            # bReserved
                1,            # wPlanes
                32,           # wBitCount
                len(payload), # dwBytesInRes
                offset,       # dwImageOffset
            )
        )
        blobs.extend(payload)
        offset += len(payload)
    dst.write_bytes(header + bytes(dir_entries) + bytes(blobs))


def build_group_icon(entries: list[tuple[int, bytes]]) -> bytes:
    """Build RT_GROUP_ICON payload referencing RT_ICON IDs 1..N."""
    out = bytearray(struct.pack("<HHH", 0, 1, len(entries)))
    for idx, (sz, payload) in enumerate(entries, start=1):
        dim = 0 if sz >= 256 else sz
        out.extend(
            struct.pack(
                "<BBBBHHIH",
                dim,          # bWidth
                dim,          # bHeight
                0,            # bColorCount
                0,            # bReserved
                1,            # wPlanes
                32,           # wBitCount
                len(payload), # dwBytesInRes
                idx,          # nID
            )
        )
    return bytes(out)


def _pad4(b: bytes) -> bytes:
    rem = len(b) % 4
    return b if rem == 0 else b + b"\x00" * (4 - rem)


def _ver_block(key: str, value: bytes, wtype: int, children: list[bytes] | None = None) -> bytes:
    key_utf16 = key.encode("utf-16-le") + b"\x00\x00"
    val_len = (len(value) // 2) if wtype == 1 else len(value)
    body = _pad4(struct.pack("<HHH", 0, val_len, wtype) + key_utf16)
    if value:
        body += value
    if children:
        body = _pad4(body)
        for idx, child in enumerate(children):
            body += child
            if idx + 1 < len(children):
                body = _pad4(body)
    return struct.pack("<H", len(body)) + body[2:]


def build_version_info(version_tuple: tuple[int, int, int, int], version_str: str) -> bytes:
    maj, minor, patch, build = version_tuple
    v_ms = (maj << 16) | minor
    v_ls = (patch << 16) | build
    fixed = struct.pack(
        "<13I",
        0xFEEF04BD, # dwSignature
        0x00010000, # dwStrucVersion
        v_ms,       # dwFileVersionMS
        v_ls,       # dwFileVersionLS
        v_ms,       # dwProductVersionMS
        v_ls,       # dwProductVersionLS
        0x3F,       # dwFileFlagsMask
        0,          # dwFileFlags
        0x00040004, # VOS_NT_WINDOWS32
        0x00000001, # VFT_APP
        0,          # dwFileSubtype
        0,          # dwFileDateMS
        0,          # dwFileDateLS
    )
    strings = [
        ("CompanyName", "iAm-182"),
        ("FileDescription", "ARTEX — Autonomous Penetration Testing Console"),
        ("FileVersion", version_str),
        ("InternalName", "artex"),
        ("LegalCopyright", "AGPL-3.0 (iAm-182/ARTEX)"),
        ("OriginalFilename", "artex.exe"),
        ("ProductName", "ARTEX"),
        ("ProductVersion", version_str),
    ]
    str_blocks = [
        _ver_block(k, v.encode("utf-16-le") + b"\x00\x00", 1)
        for k, v in strings
    ]
    lang_table = _ver_block("040904B0", b"", 1, str_blocks)
    sfi = _ver_block("StringFileInfo", b"", 1, [lang_table])
    trans = _ver_block("Translation", struct.pack("<HH", 0x0409, 0x04B0), 0)
    vfi = _ver_block("VarFileInfo", b"", 1, [trans])
    return _ver_block("VS_VERSION_INFO", fixed, 0, [sfi, vfi])


def build_rsrc_coff_amd64(resources: dict[int, dict[int, dict[int, bytes]]]) -> bytes:
    """Build a Windows x86_64 COFF .syso file containing a .rsrc section.

    resources: {type_id: {name_id: {lang_id: data_bytes}}}
    """
    # Tree layout:
    #   root dir (types) -> type dirs (names) -> name dirs (langs) -> data entries -> raw data blobs
    types = sorted(resources.keys())

    # 1. Calculate directory sizes
    def dir_size(n_entries: int) -> int:
        return 16 + n_entries * 8

    cursor = dir_size(len(types))
    type_dir_offsets: dict[int, int] = {}
    for t in types:
        type_dir_offsets[t] = cursor
        cursor += dir_size(len(resources[t]))

    name_dir_offsets: dict[tuple[int, int], int] = {}
    for t in types:
        for n in sorted(resources[t].keys()):
            name_dir_offsets[(t, n)] = cursor
            cursor += dir_size(len(resources[t][n]))

    data_entry_offsets: dict[tuple[int, int, int], int] = {}
    for t in types:
        for n in sorted(resources[t].keys()):
            for l in sorted(resources[t][n].keys()):
                data_entry_offsets[(t, n, l)] = cursor
                cursor += 16

    # Align raw data section to 8 bytes
    if cursor % 8:
        cursor += 8 - (cursor % 8)
    raw_start = cursor

    blob_offsets: dict[tuple[int, int, int], int] = {}
    blobs = bytearray()
    for t in types:
        for n in sorted(resources[t].keys()):
            for l in sorted(resources[t][n].keys()):
                payload = resources[t][n][l]
                blob_offsets[(t, n, l)] = raw_start + len(blobs)
                blobs.extend(payload)
                while len(blobs) % 4:
                    blobs.append(0)

    # 2. Emit .rsrc binary and record IMAGE_REL_AMD64_ADDR32NB relocations
    rsrc = bytearray()
    relocs: list[tuple[int, int, int]] = []  # (VirtualAddress, SymbolTableIndex, Type)

    def emit_dir(ids: list[int], target_fn, is_subdir: bool) -> None:
        rsrc.extend(struct.pack("<IIHHHH", 0, 0, 0, 0, 0, len(ids)))
        for item_id in ids:
            off = target_fn(item_id)
            if is_subdir:
                off |= 0x80000000
            rsrc.extend(struct.pack("<II", item_id, off))

    # Root directory (types)
    emit_dir(types, lambda t: type_dir_offsets[t], True)
    # Type directories (names)
    for t in types:
        names = sorted(resources[t].keys())
        emit_dir(names, lambda n, t=t: name_dir_offsets[(t, n)], True)
    # Name directories (languages)
    for t in types:
        for n in sorted(resources[t].keys()):
            langs = sorted(resources[t][n].keys())
            emit_dir(langs, lambda l, t=t, n=n: data_entry_offsets[(t, n, l)], False)
    # Data entries
    for t in types:
        for n in sorted(resources[t].keys()):
            for l in sorted(resources[t][n].keys()):
                entry_off = len(rsrc)
                assert entry_off == data_entry_offsets[(t, n, l)]
                payload = resources[t][n][l]
                # OffsetToData holds offset inside .rsrc; ADDR32NB relocation adds .rsrc RVA at link time
                relocs.append((entry_off, 0, 3))  # IMAGE_REL_AMD64_ADDR32NB = 3
                rsrc.extend(struct.pack("<IIII", blob_offsets[(t, n, l)], len(payload), 0, 0))

    while len(rsrc) < raw_start:
        rsrc.append(0)
    rsrc.extend(blobs)

    # 3. Assemble x86_64 COFF object file
    # Layout: COFF header (20) + 1 section header (40) + .rsrc data + relocs + 1 symbol (18) + string table (4)
    sec_data_off = 20 + 40
    reloc_off = sec_data_off + len(rsrc)
    symtab_off = reloc_off + len(relocs) * 10

    coff_hdr = struct.pack(
        "<HHIIIHH",
        0x8664,      # Machine = IMAGE_FILE_MACHINE_AMD64
        1,           # NumberOfSections
        0,           # TimeDateStamp
        symtab_off,  # PointerToSymbolTable
        1,           # NumberOfSymbols
        0,           # SizeOfOptionalHeader
        0,           # Characteristics
    )
    sec_hdr = struct.pack(
        "<8sIIIIIIHHI",
        b".rsrc\x00\x00\x00",  # Name
        0,                     # VirtualSize
        0,                     # VirtualAddress
        len(rsrc),             # SizeOfRawData
        sec_data_off,          # PointerToRawData
        reloc_off,             # PointerToRelocations
        0,                     # PointerToLinenumbers
        len(relocs),           # NumberOfRelocations
        0,                     # NumberOfLinenumbers
        0x40000040,            # IMAGE_SCN_CNT_INITIALIZED_DATA | IMAGE_SCN_MEM_READ
    )
    reloc_bytes = b"".join(struct.pack("<IIH", va, sym, rtype) for va, sym, rtype in relocs)
    # Symbol 0: ".rsrc" section symbol (section 1, storage class STATIC=3)
    sym_bytes = struct.pack("<8sIhHBB", b".rsrc\x00\x00\x00", 0, 1, 0, 3, 0)
    strtab = struct.pack("<I", 4)

    return coff_hdr + sec_hdr + bytes(rsrc) + reloc_bytes + sym_bytes + strtab


def main() -> int:
    version_str = sys.argv[1] if len(sys.argv) > 1 else "0.7.0.0"
    parts = [int(x) for x in version_str.lstrip("v").split(".")[:4]]
    while len(parts) < 4:
        parts.append(0)
    vtuple = (parts[0], parts[1], parts[2], parts[3])
    vdisplay = ".".join(str(x) for x in vtuple)

    if not SRC_PNG.exists():
        print(f"missing source icon: {SRC_PNG}", file=sys.stderr)
        return 1

    entries = build_ico_entries(SRC_PNG)
    write_ico(entries, OUT_ICO)

    lang_en_us = 0x0409
    resources: dict[int, dict[int, dict[int, bytes]]] = {
        3: {idx: {lang_en_us: payload} for idx, (_, payload) in enumerate(entries, start=1)},
        14: {1: {lang_en_us: build_group_icon(entries)}},
        16: {1: {lang_en_us: build_version_info(vtuple, vdisplay)}},
    }
    OUT_SYSO.write_bytes(build_rsrc_coff_amd64(resources))
    print(f"WROTE {OUT_ICO} ({OUT_ICO.stat().st_size} bytes, {len(entries)} sizes)")
    print(f"WROTE {OUT_SYSO} ({OUT_SYSO.stat().st_size} bytes, version={vdisplay})")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

# PASTEIN — Logo Concept Notes (09-12-26)

Workflow: skill logo-design Phase 3-6 · black-first · viewBox 256 · monoline system (rim/outline 13, bold 21-24) · 1 warna (#000) · tanpa text/gradient/filter/raster.

## Bahasa visual diambil dari referensi (BUkan penjiplakan)
- Lingkaran monoline besar + motif diagonal bold yang MENEMBUS tepi lingkaran (keluar satu sisi).
- Diambil: circle rim monoline 13 + elemen diagonal bold (21-24) + hole konsentris (konsep C).
- Bentuk dalam 100% baru: dog-ear sheet / brackets / monogram p. Nol trace path referensi.

## Longlist one-liner (10)
1. Foldsheet — kertas miring dog-ear, slash 45° dari lipatan menembus rim. ★
2. Brackets — [] dev membingkai slash bold menerobos bar + rim. ★
3. p-Donut — monogram p italic, descender menembus rim, bowl donat hole konsentris. ★
4. Layer-wedge — dua lembar tumpuk diagonal, lembar atas keluar rim.
5. Terminal chevron — ">" diputar diagonal, ujung keluar rim.
6. Sync arrow — panah masuk-keluar lingkaran (transfer lintas device).
7. Hole punch — lubang punch + bar diagonal menembus rim.
8. Cursor beam — I-beam teks miring menerobos rim.
9. Clipboard clip — klip disederhanakan jadi bar diagonal di rim.
10. Stack-slash — tiga garis teks, satu "jatuh" keluar rim.

Terpilih 3 terkuat & paling beda (objek / frame abstrak / letterform).

## Konsep final

### A — Foldsheet (concept-a.svg, iterasi v1→v2→v3)
- v1: crease bold nyambung ke flap → terbaca "cursor/panah" (gagal). Render + lihat → revisi.
- v2: dog-ear 44px + flap tertutup 13 + slash 21 lepas dari sudut; slash masih menyatu sudut flap → chevron "checkmark".
- v3: slash di-offset 7px dari sudut flap (garis 45° paralel), sheet digeser dari rim → dog-ear terbaca bersih, slash "meluncur" dari lipatan menembus rim kanan-atas.
- Audit 99/100 (1 warna, 0 gradient, margins L29/R29/T27.9/B29).
- Risks: detail lipatan ~2.75px @16px (masih teridentifikasi via siluet sheet+slash).

### B — Brackets (concept-b.svg, iterasi v1→v2)
- v1: slash start menempel serif bracket kiri (blob) + menyatu sudut serif kanan-atas.
- v2: slash start bebas (118,182), T-cross bersih di bar bracket kanan (y104-132), clearance serif ≥14.8px, pierce rim kanan-atas. Semua elemen satu group rotate(-15), slash 45° lokal (30° global).
- Audit 99/100, margins 29 merata.
- Cek library: brackets.svg = app-icon tile gradient/filter — beda konstruksi total, lolos shelf test.
- Risks: junction slash×bar jadi titik paling ramai; masih bersih di 16px.

### C — p-Donut (concept-c.svg, iterasi v1→v2)
- v1 terbaca "p" langsung; v2 = nusa optik (P geser kiri, stem 94/ring 140) agar masa kanan-atas vs descender kiri-bawah seimbang.
- Descender menembus rim bawah-kiri (~18px keluar), bowl = ring sw24 dengan lubang konsentris r22 (bahasa hole referensi).
- Audit 99/100, 8 anchor (paling sederhana), margins T29/B24.8 (poke disengaja).
- Risks: hampir nol; paling kuat di 16px (dua bentuk tebal saja).

## Rekomendasi: C — p-Donut
Alasan: satu ide kalimat ("p PASTEIN menembus lingkaran"), bentuk paling ownable (monogram + donat hole konsentris), paling sedikit anchor, paling tahan 16px, mirror/rotate test aman (b/q/b tidak muncul: bowl atas + descender bawah = p tegas). A paling naratif (paste sheet) tapi butuh ukuran ≥24px agar lipatan terbaca; B paling "dev-tool" tapi junction terpadat.

## Test yang dijalankan
- svg_audit.py: 3/3 score 99/100, nol error (INFO strokes-only = by-design monoline variant, didokumentasikan di sini).
- render_png.py 512 white-bg + inspeksi visual tiap iterasi (3 cycle: v1 look → fix → v2 look → fix → v3 look A).
- concept_sheet.png 1600×840 — diverifikasi visual: 3 card utuh, label/note/size-ladder 64/32/16 terbaca, C bertanda RECOMMENDED.
- Mirror/rotate/one-colour: dievaluasi saat inspeksi render (1 warna penuh; C aman, A/B simbol tidak baca terbalik).

## Deliverables
- concept-a.svg / concept-b.svg / concept-c.svg (final) + concept-*-v1/v2.svg (riwayat iterasi)
- concept_sheet.svg + concept_sheet.png (review user)
- renders/ (PNG 512 white-bg per iterasi)

## Next (menunggu pilih user)
export_variants.py --web-icons → favicon.ico + PNG 192/512 + webmanifest + static/icons/ (192/512/maskable) + favicon <link> 3 halaman.

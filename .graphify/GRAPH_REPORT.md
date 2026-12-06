# Graph Report - .  (2026-12-06)

## Corpus Check
- 96 files · ~167,217 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 1557 nodes · 3282 edges · 72 communities detected
- Extraction: 100% EXTRACTED · 0% INFERRED · 0% AMBIGUOUS
- Token cost: 0 input · 0 output
- Edge kinds: calls: 1317 · contains: 1071 · MODIFIES: 344 · method: 328 · ON_BRANCH: 144 · PARENT_OF: 78


## Input Scope
- Requested: auto
- Resolved: committed (source: default-auto)
- Included files: 96 · Candidates: 113
- Excluded: 0 untracked · 154 ignored · 0 sensitive · 0 missing committed
- Recommendation: Use --scope all or graphify.yaml inputs.corpus for a knowledge-base folder.

## Graph Freshness
- Built from Git commit: `00f2866`
- Compare this hash to `git rev-parse HEAD` before trusting freshness-sensitive graph output.
## God Nodes (most connected - your core abstractions)
1. `App` - 70 edges
2. `App` - 69 edges
3. `Ctx` - 62 edges
4. `Ctx` - 62 edges
5. `newEnv()` - 32 edges
6. `esc()` - 30 edges
7. `expect()` - 25 edges
8. `apiRaporMapel()` - 17 edges
9. `apiRaporMapelAI()` - 16 edges
10. `loginLimiter` - 15 edges

## Surprising Connections (you probably didn't know these)
- `apiPutSettings()` --calls--> `apiGetSettings()`  [EXTRACTED]
  api.go → api.go  _Bridges community 50 → community 78_
- `00f2866 v1.30.0: pengaman ujian CBT & kuis (kunci satu perangkat, catat & kunci saat meninggalkan halaman, pantauan pengawas)` --ON_BRANCH--> `claude/hello-230aaf`  [EXTRACTED]
  git → git  _Bridges community 5 → community 1_
- `1119b6b Tahap 3: mesin ujian kuis & CBT memakai hitung mundur, kirim otomatis, dan kartu hasil bersama` --ON_BRANCH--> `claude/hello-230aaf`  [EXTRACTED]
  git → git  _Bridges community 45 → community 1_
- `1202eb2 v1.28.0: soal AI bergambar & berstimulus seperti LKS; gambar di soal kuis dan file Word` --ON_BRANCH--> `claude/hello-230aaf`  [EXTRACTED]
  git → git  _Bridges community 33 → community 1_
- `1bb9e1e v1.20.0: perbaikan hasil audit keamanan, ujian, query, dan tampilan` --ON_BRANCH--> `claude/hello-230aaf`  [EXTRACTED]
  git → git  _Bridges community 15 → community 1_

## Communities

### Community 0 - "Community 0"
Cohesion: 0.03
Nodes (48): acctItems(), acctMenu(), ACT, angka(), BOOT, BUSY, CHG, collect() (+40 more)

### Community 1 - "Community 1"
Cohesion: 0.10
Nodes (54): claude/hello-230aaf, main, 01cf6c7 Perbarui peta kode graphify, 044f2aa v1.23.1: kerapian menu guru & siswa di HP: tombol absensi lebih besar + simpan menempel, kolom nama tetap terlihat di tabel rekap, kehadiran ditulis lengkap, 'Belum ada materi', 09479bb Perbarui peta kode graphify, 137792c Tahap 4: hapus 57 deklarasi CSS yang selalu ditimpa (tampilan terverifikasi identik di desktop & HP); peringatan keluar hanya saat ujian belum terkirim, 2c481ea v1.22.1: perangkat ajar AI per jenjang (SD/SMP/SMA/SMK): kelas & fase, saran mapel, validasi server, instruksi jenjang ke AI, 2f0cb47 Perbarui peta kode graphify (+46 more)

### Community 2 - "Community 2"
Cohesion: 0.05
Nodes (17): apiDeleteQuestion(), apiQuizAnswersAutosave(), apiQuizSave(), apiQuizStart(), apiQuizSubmit(), apiSaveQuestion(), quizClean(), quizDeadline() (+9 more)

### Community 3 - "Community 3"
Cohesion: 0.21
Nodes (40): client, env, fakeWA, client, env, fakeWA, expect(), newEnv() (+32 more)

### Community 4 - "Community 4"
Cohesion: 0.07
Nodes (28): cbtAttempt, examRow, apiCBTAttemptDelete(), apiCBTDelete(), apiCBTHasil(), apiCBTList(), apiCBTSave(), apiCBTSaveAnswers() (+20 more)

### Community 5 - "Community 5"
Cohesion: 0.08
Nodes (31): 00f2866 v1.30.0: pengaman ujian CBT & kuis (kunci satu perangkat, catat & kunci saat meninggalkan halaman, pantauan pengawas), dad8d11 Perbarui peta kode graphify, hasilLapor, lapor(), mulaiCBT(), TestCBTBatasNolHanyaMencatat(), TestCBTDikunciSetelahBatasPelanggaran(), TestCBTKunciPerangkat() (+23 more)

### Community 6 - "Community 6"
Cohesion: 0.09
Nodes (14): election, apiElectionResult(), apiElections(), apiElectionsForMe(), apiVote(), castVote(), apiElectionResult(), apiElections() (+6 more)

### Community 7 - "Community 7"
Cohesion: 0.07
Nodes (37): AGAMA, AI_JENJANG, AI_KELAS, AI_MAPEL, AI_PRESETS, AI_TPL, AI_TTD, aiActions() (+29 more)

### Community 8 - "Community 8"
Cohesion: 0.08
Nodes (1): App

### Community 9 - "Community 9"
Cohesion: 0.09
Nodes (4): cfgInt(), apiReturn(), perpusCfg(), App

### Community 10 - "Community 10"
Cohesion: 0.08
Nodes (30): absenCeklist(), absenRekap(), absenScanHtml(), AKSI, autoTag(), canEditEv(), doScan(), evRow() (+22 more)

### Community 11 - "Community 11"
Cohesion: 0.13
Nodes (19): raporLengkap, apiEkskulAnggotaSave(), apiEkskulCalon(), apiEkskulList(), apiEkskulNilaiSave(), apiEkskulSave(), apiRaporDocx(), apiRaporMapelSave() (+11 more)

### Community 12 - "Community 12"
Cohesion: 0.10
Nodes (17): aiTemplate, aiAdminOnly(), aiCleanInputs(), aiKeyHint(), aiProviderError(), aiReadStream(), aiRequest(), aiUsageKey() (+9 more)

### Community 13 - "Community 13"
Cohesion: 0.12
Nodes (33): avatar(), brandHtml(), btn(), copyrightHtml(), empty(), ensureThemeFloat(), esc(), examGuard() (+25 more)

### Community 14 - "Community 14"
Cohesion: 0.12
Nodes (10): promoteKelas, promoter, promoteReq, apiPromote(), nextTingkat(), nullIfEmpty(), unlistedClasses(), promoteKelas (+2 more)

### Community 15 - "Community 15"
Cohesion: 0.08
Nodes (3): 1bb9e1e v1.20.0: perbaikan hasil audit keamanan, ujian, query, dan tampilan, 5720746 SCH v1.18.0: sistem informasi sekolah (Go + SQLite), User

### Community 16 - "Community 16"
Cohesion: 0.09
Nodes (13): 2f0a9db v1.28.4: perbaiki regresi login & cek kelulusan massal dari satu IP; unduhan besar tidak terputus, 3550bcd v1.24.1: audit tahap 1 - kuis dinilai dari soal yang ditampilkan, batas unggahan publik, tugas dinilai tak tertimpa, buku berriwayat tak dihapus, putus sesi atomik, petugas bilik e-voting tercatat, 3a5fb3d Perbarui peta kode graphify, 450a912 v1.20.0: perbaiki sisa temuan audit dan risiko baru dari tinjauan ulang, 5f0b21e Perbarui peta kode graphify, 6a697c8 Perbarui peta kode graphify, 78e8f9b v1.28.2: hak cipta ReeLTech dan tautan kode sumber di menu kiri & halaman login, be1dae1 v1.28.1: perbaikan keamanan (login serentak, aturan password, berkas PPDB, formulir publik, e-voting) (+5 more)

### Community 17 - "Community 17"
Cohesion: 0.11
Nodes (12): absenResult, apiAbsenHarian(), apiAbsenHarianSave(), apiAbsenRekap(), haversine(), init(), itoa(), jamValid() (+4 more)

### Community 18 - "Community 18"
Cohesion: 0.10
Nodes (5): apiDelete(), apiDeleteChild(), onlyDigits(), activeYear(), Ctx

### Community 19 - "Community 19"
Cohesion: 0.14
Nodes (12): sibiBook, apiSibiImport(), apiSibiSearch(), cacheName(), ebookCacheMax(), nullStr(), safeFileName(), sibiFetch() (+4 more)

### Community 20 - "Community 20"
Cohesion: 0.11
Nodes (2): tingkatDariNama(), Ctx

### Community 21 - "Community 21"
Cohesion: 0.10
Nodes (15): adminDash(), adminPengaturan(), fmtBytes(), KEYMAP, ROMAWI, SET_PAGES, SET_SECTIONS, setCard() (+7 more)

### Community 22 - "Community 22"
Cohesion: 0.13
Nodes (19): bookCard(), bookCover(), bookRead(), circBorrow(), circLog(), circMember(), circUpdate(), hasEbook() (+11 more)

### Community 23 - "Community 23"
Cohesion: 0.15
Nodes (9): apiWAConfigSave(), cfgOn(), cfgStr(), waFill(), waHost(), waNama(), waNumber(), waOneLine() (+1 more)

### Community 24 - "Community 24"
Cohesion: 0.15
Nodes (8): apiJournal(), apiNoteDelete(), apiNotes(), apiNoteSave(), apiNoteStudents(), apiWaliClasses(), apiWaliDetail(), str2()

### Community 25 - "Community 25"
Cohesion: 0.15
Nodes (9): periode, apiEkskulAnggota(), apiRaporKelas(), apiRaporMapel(), apiRaporMapelAI(), deskripsiKoku(), jumlahKuis(), saranCapaian() (+1 more)

### Community 26 - "Community 26"
Cohesion: 0.14
Nodes (8): cekPassword(), hashToken(), bad(), apiVersion(), bad(), clientIP(), hashToken(), limitKey()

### Community 27 - "Community 27"
Cohesion: 0.12
Nodes (5): apiPPDBInfo(), ppdbOpen(), randDigits(), apiPPDBInfo(), ppdbOpen()

### Community 28 - "Community 28"
Cohesion: 0.23
Nodes (3): loginLimiter, clientIP(), limitKey()

### Community 29 - "Community 29"
Cohesion: 0.16
Nodes (10): addColumn(), apiGetConfig(), apiPutConfig(), apiPutModules(), getConfig(), init(), kvForget(), kvGet() (+2 more)

### Community 30 - "Community 30"
Cohesion: 0.13
Nodes (19): afterSave(), closeModal(), errBox(), go(), head(), isAdm(), judulKeHeader(), loadScript() (+11 more)

### Community 31 - "Community 31"
Cohesion: 0.15
Nodes (19): api(), apiFetch(), apiJSON(), applyTheme(), checkVersion(), confirmBox(), cycleTheme(), DEL() (+11 more)

### Community 32 - "Community 32"
Cohesion: 0.13
Nodes (4): bukaPPDB(), TestBerkasPPDBHanyaUntukPengelola(), TestPPDBDuplikatTidakMembocorkanNomor(), TestPPDBWhatsAppTidakBisaDisalahgunakan()

### Community 33 - "Community 33"
Cohesion: 0.13
Nodes (11): 1202eb2 v1.28.0: soal AI bergambar & berstimulus seperti LKS; gambar di soal kuis dan file Word, 334b045 v1.19.2: dropdown pilih-atau-ketik ramah HP, panah select seragam, Asisten AI satu kolom di HP, 4bf3551 v1.29.0: backup lengkap (.zip) & pemulihan aman, backup harian di disk lain, ketahanan dari audit, b374e0b Siapkan repo publik: lisensi AGPL-3.0, README & tutorial instalasi baru, rilis otomatis, b86971e v1.19.1: mapel yang diampu guru diutamakan di Asisten AI dan CBT, c9b9c9d v1.19.0: impor e-book dari Buku Kemendikbud, PDF disimpan saat pertama dibuka, dce42f0 Perbarui peta kode graphify, migration (+3 more)

### Community 34 - "Community 34"
Cohesion: 0.18
Nodes (12): pageRapor(), raporHtml(), RP_EKSKUL, RP_KOKU, rpAtur(), rpEkskul(), rpGetRapor(), rpMapel() (+4 more)

### Community 35 - "Community 35"
Cohesion: 0.15
Nodes (4): kunciUjian(), TestCBTDinilaiOtomatisSetelahWaktuHabis(), TestCBTSoalTambahanTidakMenurunkanNilai(), TestKirimUlangSetelahDinilaiOtomatis()

### Community 36 - "Community 36"
Cohesion: 0.16
Nodes (9): statusRecorder, apiAudit(), applyTimezone(), checkPassword(), dayRangeUTC(), init(), pageParams(), withBcrypt() (+1 more)

### Community 37 - "Community 37"
Cohesion: 0.30
Nodes (12): apiAIDocDocx(), buildDocx(), docxBody(), docxKop(), docxPara(), docxRuns(), docxTable(), docxTTD() (+4 more)

### Community 38 - "Community 38"
Cohesion: 0.18
Nodes (8): forbidden(), notFound(), writeErr(), apiErr, bisaDipaksa, forbidden(), apiErr, bisaDipaksa

### Community 39 - "Community 39"
Cohesion: 0.19
Nodes (8): JAM_KE, JENIS_CAT, KATEGORI_CAT, monthInput(), pageCatatan(), pageJurnal(), pageWaliKelas(), validBulan()

### Community 40 - "Community 40"
Cohesion: 0.20
Nodes (6): apiDeleteCourse(), apiDeleteUser(), apiSaveUser(), b2i(), userIn, userIn

### Community 41 - "Community 41"
Cohesion: 0.16
Nodes (6): 1e19524 Tahap 1: peserta LJK ikut riwayat kelas, validasi jam absensi, dasbor guru per tahun aktif, cache & halaman publik lebih aman, muat paralel, 79219a2 v1.26.0: pagination bernomor seragam di 7 daftar besar (Siswa/Guru, Kelulusan, Catatan, Log, PPDB, Inventaris, Perpustakaan); saringan & cari di server; cetak/CSV tetap semua data, ae5fa1f Perbarui peta kode graphify, GRAD, BERKAS, PPDB_ST

### Community 42 - "Community 42"
Cohesion: 0.25
Nodes (11): isHTTPS(), main(), newLoginLimiter(), newStaticHandler(), notFound(), printAddresses(), securityHeaders(), versionString() (+3 more)

### Community 43 - "Community 43"
Cohesion: 0.23
Nodes (10): findMarkers(), homography(), LJK, ljkPos(), ljkProcess(), ljkRead(), ljkRedraw(), ljkSheet() (+2 more)

### Community 44 - "Community 44"
Cohesion: 0.29
Nodes (11): noKelas(), siswaCourse(), siswaDash(), siswaData(), siswaKuis(), siswaMapel(), siswaNilai(), siswaTugas() (+3 more)

### Community 45 - "Community 45"
Cohesion: 0.21
Nodes (9): 1119b6b Tahap 3: mesin ujian kuis & CBT memakai hitung mundur, kirim otomatis, dan kartu hasil bersama, bcd8537 Tahap 2: inti permintaan bersama + batal saat pindah menu, helper kamera/scan/password bersama, jendela dialog aksesibel, cbtKunciHtml(), cbtTerkunci(), cbtTimeText(), pageCBT(), pageCBTUjian(), renderCbt() (+1 more)

### Community 46 - "Community 46"
Cohesion: 0.23
Nodes (1): loginLimiter

### Community 47 - "Community 47"
Cohesion: 0.19
Nodes (4): siswaID(), TestAbsensiMapelAlurLengkap(), TestPinjamKembaliBuku(), TestTugasBuatKumpulNilai()

### Community 48 - "Community 48"
Cohesion: 0.15
Nodes (13): comboHtml(), comboItems(), examTime(), fieldHtml(), monthNow(), opts(), pad(), pagerNav() (+5 more)

### Community 49 - "Community 49"
Cohesion: 0.21
Nodes (12): cacheTTL(), clone(), GET(), jenjangDiatur(), kelasOpts(), mapelOpts(), mapelUmumJenjang(), saran() (+4 more)

### Community 50 - "Community 50"
Cohesion: 0.33
Nodes (7): apiPutSettings(), apiSaveClass(), cleanDeadline(), cleanURL(), deref(), required(), str()

### Community 52 - "Community 52"
Cohesion: 0.27
Nodes (6): aiJenjang(), rppFase(), rppMenitJP(), rppNum(), rppPrompt(), rppWaktu()

### Community 53 - "Community 53"
Cohesion: 0.33
Nodes (4): apiKalender(), jamLokal(), localDay(), tglJamLokal()

### Community 54 - "Community 54"
Cohesion: 0.24
Nodes (3): pngDataURL(), TestPPDBDitolakTidakMenyimpanBerkas(), TestUnggahanPublikDibatasiHarian()

### Community 55 - "Community 55"
Cohesion: 0.33
Nodes (8): bilikHtml(), bilikOpen(), bilikScan(), elStatus(), evoteVoter(), hasilHtml(), hasilUtama(), pageEvoting()

### Community 56 - "Community 56"
Cohesion: 0.31
Nodes (8): skorMapel, tugasNilai, nilaiAkhir(), rata(), skorDariRekap(), toF(), skorMapel, tugasNilai

### Community 57 - "Community 57"
Cohesion: 0.33
Nodes (7): xlsxSheet, xlsxSheet, angkaXlsx(), buildXlsx(), kolomXlsx(), namaSheetXlsx(), sheetXML()

### Community 58 - "Community 58"
Cohesion: 0.25
Nodes (2): TestBackupLengkapDanPulihkan(), unduhBackupLengkap()

### Community 60 - "Community 60"
Cohesion: 0.36
Nodes (8): cartTotal(), kasirBarang(), kasirLaporan(), pageKasir(), posAdd(), renderCart(), showStruk(), strukHtml()

### Community 61 - "Community 61"
Cohesion: 0.29
Nodes (2): apiRekapMe(), nilaiSiswa()

### Community 62 - "Community 62"
Cohesion: 0.39
Nodes (6): bongkarZipBackup(), ekstrak(), periksaDatabaseBackup(), pulihkanBackup(), salinFile(), tulisZipBackup()

### Community 63 - "Community 63"
Cohesion: 0.36
Nodes (4): ensureAdmin(), hashPassword(), nowStr(), randomPassword()

### Community 64 - "Community 64"
Cohesion: 0.36
Nodes (4): apiPortoCatatan(), apiPortoDelete(), apiPortoList(), apiRaporTugasku()

### Community 65 - "Community 65"
Cohesion: 0.36
Nodes (6): mcq, apiCBTSoalBatch(), apiQuizQuestionBatch(), parseBatch(), parseMCQ(), mcq

### Community 66 - "Community 66"
Cohesion: 0.29
Nodes (2): apiSale(), apiSell()

### Community 68 - "Community 68"
Cohesion: 0.29
Nodes (4): nextYearName(), NK_AKSI, pageNaik(), ROMAN

### Community 71 - "Community 71"
Cohesion: 0.67
Nodes (5): f(), fmtSkor(), sama(), TestNilaiAkhirDiRekapDanSiswaSama(), TestRumusNilaiAkhir()

### Community 72 - "Community 72"
Cohesion: 0.40
Nodes (2): staticFile, staticFile

### Community 73 - "Community 73"
Cohesion: 0.40
Nodes (5): lampHtml(), logoSrc(), safeUrl(), schoolHead(), ytId()

### Community 74 - "Community 74"
Cohesion: 0.50
Nodes (2): manUjianDetail(), pageManUjian()

### Community 77 - "Community 77"
Cohesion: 0.50
Nodes (2): KODE_SURAT, SURAT_ST

### Community 78 - "Community 78"
Cohesion: 0.67
Nodes (1): apiGetSettings()

## Knowledge Gaps
- **121 isolated node(s):** `lampiran`, `userIn`, `docxOpts`, `migration`, `absenResult` (+116 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **Thin community `Community 8`** (1 nodes): `App`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 20`** (2 nodes): `tingkatDariNama()`, `Ctx`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 46`** (1 nodes): `loginLimiter`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 58`** (2 nodes): `TestBackupLengkapDanPulihkan()`, `unduhBackupLengkap()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 61`** (2 nodes): `apiRekapMe()`, `nilaiSiswa()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 66`** (2 nodes): `apiSale()`, `apiSell()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 72`** (2 nodes): `staticFile`, `staticFile`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 74`** (2 nodes): `manUjianDetail()`, `pageManUjian()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 77`** (2 nodes): `KODE_SURAT`, `SURAT_ST`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.
- **Thin community `Community 78`** (1 nodes): `apiGetSettings()`
  Too small to be a meaningful cluster - may be noise or needs more connections extracted.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `App` connect `Community 9` to `Community 15`, `Community 17`, `Community 19`, `Community 27`, `Community 26`, `Community 6`, `Community 23`, `Community 46`, `Community 4`, `Community 2`, `Community 38`, `Community 37`, `Community 29`, `Community 18`, `Community 78`, `Community 42`?**
  _High betweenness centrality (0.071) - this node is a cross-community bridge._
- **Why does `App` connect `Community 8` to `Community 15`, `Community 17`, `Community 62`, `Community 19`, `Community 9`, `Community 26`, `Community 27`, `Community 6`, `Community 23`, `Community 4`, `Community 2`, `Community 38`, `Community 37`, `Community 29`, `Community 18`, `Community 78`?**
  _High betweenness centrality (0.070) - this node is a cross-community bridge._
- **Why does `Ctx` connect `Community 18` to `Community 38`, `Community 25`, `Community 12`, `Community 53`, `Community 26`, `Community 27`, `Community 64`, `Community 11`, `Community 29`, `Community 6`, `Community 24`, `Community 20`, `Community 40`, `Community 46`, `Community 17`, `Community 4`, `Community 2`, `Community 42`?**
  _High betweenness centrality (0.060) - this node is a cross-community bridge._
- **What connects `lampiran`, `userIn`, `docxOpts` to the rest of the system?**
  _121 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Community 0` be split into smaller, more focused modules?**
  _Cohesion score 0.02566158781074579 - nodes in this community are weakly interconnected._
- **Should `Community 1` be split into smaller, more focused modules?**
  _Cohesion score 0.1 - nodes in this community are weakly interconnected._
- **Should `Community 2` be split into smaller, more focused modules?**
  _Cohesion score 0.050314465408805034 - nodes in this community are weakly interconnected._
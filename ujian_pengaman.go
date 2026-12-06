package main

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"net/http"
	"strings"
)

// Pengaman ujian CBT & kuis mapel.
//
//   - Kunci perangkat: attempt CBT terikat ke perangkat (browser) yang pertama memulainya. Login dari HP/PC lain
//     (joki, atau teman yang memakai akun) ditolak sampai pengawas menekan "Buka kunci".
//   - Pelanggaran: tampilan siswa melaporkan setiap kali siswa meninggalkan halaman ujian (pindah aplikasi/tab,
//     layar terbagi, keluar dari layar penuh). Semua tercatat untuk pengawas; setelah batas tertentu ujian dikunci
//     dan hanya pengawas yang bisa membukanya. Batas 0 = hanya dicatat.
//
// Ini pengaman di tingkat browser: tidak bisa mencegah HP kedua atau foto layar. Tujuannya membuat kecurangan
// mudah terlihat oleh pengawas, bukan mustahil.

const maxCatatanPelanggaran = 100

func init() {
	for _, c := range [][3]string{
		{"exams", "batas_pelanggaran", "INTEGER NOT NULL DEFAULT 3"},
		{"exams", "kunci_perangkat", "INTEGER NOT NULL DEFAULT 1"},
		{"exam_attempts", "perangkat", "TEXT"},
		{"exam_attempts", "pelanggaran", "INTEGER NOT NULL DEFAULT 0"},
		{"exam_attempts", "pelanggaran_buka", "INTEGER NOT NULL DEFAULT 0"}, // jumlah pelanggaran saat terakhir dibuka pengawas
		{"exam_attempts", "terkunci", "INTEGER NOT NULL DEFAULT 0"},
		{"exam_attempts", "catatan", "TEXT"}, // JSON [{w: waktu, j: jenis, d: detik}]
		{"exam_attempts", "aktif_at", "TEXT"},
		{"quiz_attempts", "pelanggaran", "INTEGER NOT NULL DEFAULT 0"},
		{"quiz_attempts", "catatan", "TEXT"},
	} {
		c := c
		moduleMigrations = append(moduleMigrations, func(db *sql.DB) error { return addColumn(db, c[0], c[1], c[2]) })
	}
	moduleRoutes = append(moduleRoutes, func(a *App, m *http.ServeMux) {
		m.HandleFunc("POST /api/cbt/{id}/pelanggaran", a.mod("ujian", "siswa", apiCBTPelanggaran))
		m.HandleFunc("POST /api/cbt-attempt/{id}/buka", a.mod("ujian", "admin,guru", apiCBTBukaKunci))
		m.HandleFunc("POST /api/quizzes/{id}/pelanggaran", a.mod("lms", "siswa", apiKuisPelanggaran))
	})
}

// perangkatID: sidik perangkat dari header X-Perangkat (acak, disimpan di localStorage browser siswa).
// Disimpan dalam bentuk hash; kosong bila klien lama tidak mengirimnya.
func perangkatID(c *Ctx) string {
	v := strings.TrimSpace(c.R.Header.Get("X-Perangkat"))
	if len(v) < 16 || len(v) > 64 {
		return ""
	}
	h := sha256.Sum256([]byte(v))
	return hex.EncodeToString(h[:12])
}

var (
	errUjianTerkunci = apiErr{423, "Ujian Anda dikunci karena terlalu sering meninggalkan halaman ujian. " +
		"Panggil pengawas untuk membuka kunci. Jawaban yang sudah tersimpan tidak hilang."}
	errPerangkatLain = apiErr{423, "Ujian ini sedang dikerjakan di perangkat lain. Bila Anda memang pindah perangkat " +
		"(mis. HP mati), minta pengawas menekan \"Buka kunci\", lalu coba lagi."}
)

// pengamanCBT memeriksa attempt yang sedang berjalan: terkunci, atau dikerjakan dari perangkat lain.
// Attempt tanpa perangkat tercatat (attempt lama / baru dibuka pengawas) selalu boleh.
func pengamanCBT(c *Ctx, kunciPerangkat, terkunci int, perangkat sql.NullString) error {
	if terkunci == 1 {
		return errUjianTerkunci
	}
	if kunciPerangkat == 1 && perangkat.Valid && perangkat.String != "" {
		if dev := perangkatID(c); dev != perangkat.String {
			return errPerangkatLain
		}
	}
	return nil
}

// klaimPerangkat mengikat attempt yang belum punya perangkat ke perangkat ini (saat siswa mulai/lanjut).
func klaimPerangkat(c *Ctx, examID int64) error {
	dev := perangkatID(c)
	if dev == "" {
		return nil
	}
	var now sql.NullString
	if err := c.A.db.QueryRow(`UPDATE exam_attempts SET perangkat=COALESCE(NULLIF(perangkat,''), ?)
		WHERE exam_id=? AND siswa_id=? AND selesai=0 RETURNING perangkat`, dev, examID, c.U.ID).Scan(&now); err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}
	if now.String != dev { // perangkat lain mengklaim lebih dulu (dua perangkat menekan "Mulai" bersamaan)
		return errPerangkatLain
	}
	return nil
}

func jenisPelanggaran(j string) string {
	switch j {
	case "keluar", "layar_penuh", "salin":
		return j
	}
	return "keluar"
}

// apiCBTPelanggaran: (siswa) tampilan melapor bahwa siswa meninggalkan halaman ujian.
func apiCBTPelanggaran(c *Ctx) error {
	var in struct {
		Jenis string `json:"jenis"`
		Detik int    `json:"detik"`
	}
	c.Bind(&in)
	if in.Detik < 0 || in.Detik > 86400 {
		in.Detik = 0
	}
	var n, buka, kunci, batas int
	err := c.A.db.QueryRow(`UPDATE exam_attempts SET pelanggaran=pelanggaran+1,
		catatan=CASE WHEN json_array_length(COALESCE(catatan,'[]')) < ? THEN json_insert(COALESCE(catatan,'[]'), '$[#]', json_object('w', ?, 'j', ?, 'd', ?)) ELSE catatan END,
		terkunci=CASE WHEN (SELECT batas_pelanggaran FROM exams WHERE id=exam_id) > 0
			AND pelanggaran+1-pelanggaran_buka >= (SELECT batas_pelanggaran FROM exams WHERE id=exam_id) THEN 1 ELSE terkunci END
		WHERE exam_id=? AND siswa_id=? AND selesai=0 AND (COALESCE(perangkat,'')='' OR perangkat=?)
		RETURNING pelanggaran, pelanggaran_buka, terkunci, (SELECT batas_pelanggaran FROM exams WHERE id=exam_id)`,
		maxCatatanPelanggaran, nowStr(), jenisPelanggaran(in.Jenis), in.Detik, c.ID("id"), c.U.ID, perangkatID(c)).
		Scan(&n, &buka, &kunci, &batas)
	if err == sql.ErrNoRows {
		return c.JSON(map[string]any{"pelanggaran": 0, "batas": 0, "terkunci": false})
	} else if err != nil {
		return err
	}
	return c.JSON(map[string]any{"pelanggaran": n - buka, "batas": batas, "terkunci": kunci == 1})
}

// apiCBTBukaKunci: (pengawas/guru) buka kunci ujian siswa. Hitungan pelanggaran dimulai lagi dari nol dan
// perangkat dilepas, jadi siswa boleh melanjutkan di perangkat mana pun (perangkat pertama yang membuka akan terkunci lagi).
func apiCBTBukaKunci(c *Ctx) error {
	var examID int64
	if c.A.db.QueryRow(`SELECT exam_id FROM exam_attempts WHERE id=?`, c.ID("id")).Scan(&examID) != nil {
		return notFound()
	}
	if !c.ownsExam(examID) {
		return forbidden()
	}
	res, err := c.A.db.Exec(`UPDATE exam_attempts SET terkunci=0, pelanggaran_buka=pelanggaran, perangkat=NULL WHERE id=? AND selesai=0`, c.ID("id"))
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return bad("Siswa ini sudah selesai mengerjakan.")
	}
	return c.OK()
}

// apiKuisPelanggaran: kuis mapel hanya mencatat (tidak mengunci); guru melihat jumlahnya di daftar hasil.
func apiKuisPelanggaran(c *Ctx) error {
	var in struct {
		Jenis string `json:"jenis"`
		Detik int    `json:"detik"`
	}
	c.Bind(&in)
	if in.Detik < 0 || in.Detik > 86400 {
		in.Detik = 0
	}
	var n int
	err := c.A.db.QueryRow(`UPDATE quiz_attempts SET pelanggaran=pelanggaran+1,
		catatan=CASE WHEN json_array_length(COALESCE(catatan,'[]')) < ? THEN json_insert(COALESCE(catatan,'[]'), '$[#]', json_object('w', ?, 'j', ?, 'd', ?)) ELSE catatan END
		WHERE quiz_id=? AND siswa_id=? AND selesai=0 RETURNING pelanggaran`,
		maxCatatanPelanggaran, nowStr(), jenisPelanggaran(in.Jenis), in.Detik, c.ID("id"), c.U.ID).Scan(&n)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	return c.JSON(map[string]any{"pelanggaran": n, "batas": 0, "terkunci": false})
}

// pengamanInfo: batas & sisa pelanggaran untuk tampilan siswa (peringatan "pelanggaran 1 dari 3").
func pengamanInfo(c *Ctx, examID int64) map[string]any {
	var batas, n, buka int
	c.A.reader().QueryRow(`SELECT e.batas_pelanggaran, t.pelanggaran, t.pelanggaran_buka FROM exam_attempts t JOIN exams e ON e.id=t.exam_id
		WHERE t.exam_id=? AND t.siswa_id=?`, examID, c.U.ID).Scan(&batas, &n, &buka)
	return map[string]any{"batas": batas, "pelanggaran": n - buka}
}

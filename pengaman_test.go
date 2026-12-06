package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// Pengaman ujian: kunci perangkat, catat & kunci setelah meninggalkan halaman, buka kunci oleh pengawas.

const (
	hpSiswa  = "perangkat-hp-siswa-0001"
	hpTeman  = "perangkat-hp-teman-0002"
	pcLab    = "perangkat-pc-lab-00003"
	tokenMTK = "MTK26"
)

func mulaiCBT(t *testing.T, s *client, exam int64) (int, []byte) {
	t.Helper()
	return s.do("POST", fmt.Sprintf("/api/cbt/%d/start", exam), map[string]string{"token": tokenMTK})
}

func TestCBTKunciPerangkat(t *testing.T) {
	e := newEnv(t)
	exam := e.id(`SELECT id FROM exams LIMIT 1`)
	hp := e.login("siswa001", "siswa123")
	hp.perangkat = hpSiswa
	code, b := mulaiCBT(t, hp, exam)
	expect(t, "mulai di HP sendiri", code, 200, b)

	// akun yang sama dipakai di HP lain (joki / teman): mulai, simpan, kirim, dan lapor semuanya ditolak
	teman := e.login("siswa001", "siswa123")
	teman.perangkat = hpTeman
	code, b = mulaiCBT(t, teman, exam)
	expect(t, "lanjut di perangkat lain", code, 423, b)
	code, b = teman.do("POST", fmt.Sprintf("/api/cbt/%d/save", exam), map[string]any{"answers": map[string]string{"1": "a"}})
	expect(t, "simpan dari perangkat lain", code, 423, b)
	code, b = teman.do("POST", fmt.Sprintf("/api/cbt/%d/submit", exam), map[string]any{"answers": map[string]string{"1": "a"}})
	expect(t, "kirim dari perangkat lain", code, 423, b)
	// perangkat tanpa sidik (mis. alat lain) juga ditolak
	tanpa := e.login("siswa001", "siswa123")
	code, b = mulaiCBT(t, tanpa, exam)
	expect(t, "lanjut tanpa sidik perangkat", code, 423, b)

	// HP sendiri tetap lancar, termasuk setelah login ulang (sidik perangkat tersimpan di browser)
	hp2 := e.login("siswa001", "siswa123")
	hp2.perangkat = hpSiswa
	code, b = mulaiCBT(t, hp2, exam)
	expect(t, "login ulang di HP yang sama", code, 200, b)
	code, b = hp2.do("POST", fmt.Sprintf("/api/cbt/%d/save", exam), map[string]any{"answers": map[string]string{}})
	expect(t, "simpan di HP sendiri", code, 200, b)

	// HP mati: pengawas membuka kunci, siswa pindah ke PC lab; PC lab yang kini terikat
	guru := e.login("guru001", "guru123")
	att := e.id(`SELECT id FROM exam_attempts WHERE exam_id=?`, exam)
	code, b = guru.do("POST", fmt.Sprintf("/api/cbt-attempt/%d/buka", att), nil)
	expect(t, "pengawas buka kunci", code, 200, b)
	pc := e.login("siswa001", "siswa123")
	pc.perangkat = pcLab
	code, b = mulaiCBT(t, pc, exam)
	expect(t, "pindah ke PC lab setelah dibuka", code, 200, b)
	code, b = mulaiCBT(t, hp2, exam)
	expect(t, "HP lama setelah pindah", code, 423, b)

	// guru lain tidak boleh membuka kunci ujian yang bukan miliknya
	g2 := e.login("guru002", "guru123")
	code, b = g2.do("POST", fmt.Sprintf("/api/cbt-attempt/%d/buka", att), nil)
	expect(t, "guru lain buka kunci", code, 403, b)
	// siswa tidak boleh membuka kuncinya sendiri
	code, b = pc.do("POST", fmt.Sprintf("/api/cbt-attempt/%d/buka", att), nil)
	expect(t, "siswa buka kunci sendiri", code, 403, b)
}

func TestCBTKunciPerangkatBisaDimatikan(t *testing.T) {
	e := newEnv(t)
	exam := e.id(`SELECT id FROM exams LIMIT 1`)
	e.app.db.Exec(`UPDATE exams SET kunci_perangkat=0 WHERE id=?`, exam)
	a := e.login("siswa001", "siswa123")
	a.perangkat = hpSiswa
	code, b := mulaiCBT(t, a, exam)
	expect(t, "mulai", code, 200, b)
	c := e.login("siswa001", "siswa123")
	c.perangkat = pcLab
	code, b = mulaiCBT(t, c, exam)
	expect(t, "pindah perangkat saat kunci perangkat mati", code, 200, b)
}

type hasilLapor struct {
	Pelanggaran int  `json:"pelanggaran"`
	Batas       int  `json:"batas"`
	Terkunci    bool `json:"terkunci"`
}

func lapor(t *testing.T, s *client, exam int64) hasilLapor {
	t.Helper()
	var r hasilLapor
	if code := s.json("POST", fmt.Sprintf("/api/cbt/%d/pelanggaran", exam), map[string]any{"jenis": "keluar", "detik": 7}, &r); code != 200 {
		t.Fatalf("lapor pelanggaran: %d", code)
	}
	return r
}

func TestCBTDikunciSetelahBatasPelanggaran(t *testing.T) {
	e := newEnv(t)
	exam := e.id(`SELECT id FROM exams LIMIT 1`)
	s := e.login("siswa001", "siswa123")
	s.perangkat = hpSiswa
	if code, b := mulaiCBT(t, s, exam); code != 200 {
		t.Fatalf("mulai: %d %s", code, b)
	}
	// bawaan: 3 kali
	if r := lapor(t, s, exam); r.Pelanggaran != 1 || r.Batas != 3 || r.Terkunci {
		t.Fatalf("pelanggaran 1: %+v", r)
	}
	lapor(t, s, exam)
	if r := lapor(t, s, exam); !r.Terkunci || r.Pelanggaran != 3 {
		t.Fatalf("pelanggaran ke-3 harus mengunci: %+v", r)
	}
	// terkunci: lanjut, simpan, kirim ditolak; jawaban tersimpan tidak berubah
	code, b := mulaiCBT(t, s, exam)
	expect(t, "lanjut saat terkunci", code, 423, b)
	if !strings.Contains(string(b), "pengawas") {
		t.Errorf("pesan terkunci tidak menyebut pengawas: %s", b)
	}
	code, b = s.do("POST", fmt.Sprintf("/api/cbt/%d/save", exam), map[string]any{"answers": map[string]string{"1": "a"}})
	expect(t, "simpan saat terkunci", code, 423, b)
	code, b = s.do("POST", fmt.Sprintf("/api/cbt/%d/submit", exam), map[string]any{"answers": map[string]string{"1": "a"}})
	expect(t, "kirim saat terkunci", code, 423, b)

	// pengawas melihat statusnya di Hasil
	guru := e.login("guru001", "guru123")
	var rows []map[string]any
	guru.json("GET", fmt.Sprintf("/api/cbt/%d/hasil", exam), nil, &rows)
	var baris map[string]any
	for _, r := range rows {
		if r["username"] == "siswa001" {
			baris = r
		}
	}
	if baris == nil || baris["terkunci"] != float64(1) || baris["pelanggaran"] != float64(3) {
		t.Fatalf("hasil untuk pengawas: %+v", baris)
	}
	var cat []map[string]any
	json.Unmarshal([]byte(fmt.Sprint(baris["catatan"])), &cat)
	if len(cat) != 3 || cat[0]["j"] != "keluar" || cat[0]["d"] != float64(7) {
		t.Errorf("catatan pelanggaran: %v", baris["catatan"])
	}

	// dibuka: hitungan mulai lagi, total tetap tercatat
	att := e.id(`SELECT id FROM exam_attempts WHERE exam_id=?`, exam)
	code, b = guru.do("POST", fmt.Sprintf("/api/cbt-attempt/%d/buka", att), nil)
	expect(t, "buka kunci", code, 200, b)
	code, b = mulaiCBT(t, s, exam)
	expect(t, "lanjut setelah dibuka", code, 200, b)
	if r := lapor(t, s, exam); r.Pelanggaran != 1 || r.Terkunci {
		t.Errorf("setelah dibuka hitungan harus mulai dari 1: %+v", r)
	}
	var total int
	e.app.db.QueryRow(`SELECT pelanggaran FROM exam_attempts WHERE id=?`, att).Scan(&total)
	if total != 4 {
		t.Errorf("total pelanggaran tercatat %d, harusnya 4", total)
	}
	code, b = s.do("POST", fmt.Sprintf("/api/cbt/%d/submit", exam), map[string]any{"answers": map[string]string{}})
	expect(t, "kirim setelah dibuka", code, 200, b)
	code, b = guru.do("POST", fmt.Sprintf("/api/cbt-attempt/%d/buka", att), nil)
	expect(t, "buka kunci siswa yang sudah selesai", code, 400, b)
}

func TestCBTBatasNolHanyaMencatat(t *testing.T) {
	e := newEnv(t)
	exam := e.id(`SELECT id FROM exams LIMIT 1`)
	guru := e.login("guru001", "guru123")
	// ubah lewat API: batas 0
	var x map[string]any
	var list []map[string]any
	guru.json("GET", "/api/cbt", nil, &list)
	for _, r := range list {
		if r["id"] == float64(exam) {
			x = r
		}
	}
	if x == nil || x["batas_pelanggaran"] != float64(3) || x["kunci_perangkat"] != float64(1) {
		t.Fatalf("bawaan pengaman ujian: %+v", x)
	}
	var kelas []int64
	json.Unmarshal([]byte(fmt.Sprint(x["kelas_ids"])), &kelas)
	body := map[string]any{"judul": x["judul"], "mapel": x["mapel"], "kelas_ids": kelas, "mulai": x["mulai"], "selesai": x["selesai"],
		"durasi_menit": x["durasi_menit"], "jumlah_opsi": x["jumlah_opsi"], "acak_soal": true, "acak_opsi": true, "token": tokenMTK,
		"tampil_nilai": true, "batas_pelanggaran": 0, "kunci_perangkat": true}
	code, b := guru.do("PUT", fmt.Sprintf("/api/cbt/%d", exam), body)
	expect(t, "ubah batas 0", code, 200, b)
	body["batas_pelanggaran"] = 99
	code, b = guru.do("PUT", fmt.Sprintf("/api/cbt/%d", exam), body)
	expect(t, "batas di luar rentang", code, 400, b)

	s := e.login("siswa001", "siswa123")
	s.perangkat = hpSiswa
	mulaiCBT(t, s, exam)
	for i := 0; i < 8; i++ {
		if r := lapor(t, s, exam); r.Terkunci {
			t.Fatalf("batas 0 tidak boleh mengunci: %+v", r)
		}
	}
	code, b = s.do("POST", fmt.Sprintf("/api/cbt/%d/save", exam), map[string]any{"answers": map[string]string{}})
	expect(t, "simpan dengan batas 0", code, 200, b)
	// klien lama (tanpa kolom pengaman) tidak mengubah pengaturan
	delete(body, "batas_pelanggaran")
	delete(body, "kunci_perangkat")
	body["batas_pelanggaran"] = nil
	guru.do("PUT", fmt.Sprintf("/api/cbt/%d", exam), body)
	var batas int
	e.app.db.QueryRow(`SELECT batas_pelanggaran FROM exams WHERE id=?`, exam).Scan(&batas)
	if batas != 0 {
		t.Errorf("pengaturan batas berubah oleh permintaan tanpa kolom itu: %d", batas)
	}
}

func TestKuisMencatatPelanggaran(t *testing.T) {
	e := newEnv(t)
	quiz := e.id(`SELECT q.id FROM quizzes q JOIN courses c ON c.id=q.course_id JOIN classes k ON k.id=c.kelas_id
		WHERE k.id=(SELECT kelas_id FROM users WHERE username='siswa001') AND NOT EXISTS (SELECT 1 FROM quiz_attempts t WHERE t.quiz_id=q.id AND t.siswa_id=(SELECT id FROM users WHERE username='siswa001')) LIMIT 1`)
	s := e.login("siswa001", "siswa123")
	code, b := s.do("POST", fmt.Sprintf("/api/quizzes/%d/start", quiz), nil)
	expect(t, "mulai kuis", code, 200, b)
	for i := 0; i < 2; i++ {
		code, b = s.do("POST", fmt.Sprintf("/api/quizzes/%d/pelanggaran", quiz), map[string]any{"jenis": "keluar", "detik": 4})
		expect(t, "lapor kuis", code, 200, b)
	}
	guru := e.login("guru001", "guru123")
	var rows []map[string]any
	guru.json("GET", fmt.Sprintf("/api/quizzes/%d/attempts", quiz), nil, &rows)
	lihat := false
	for _, r := range rows {
		if r["username"] == "siswa001" {
			lihat = r["pelanggaran"] == float64(2)
		}
	}
	if !lihat {
		t.Errorf("guru tidak melihat pelanggaran kuis: %+v", rows)
	}
}

// 300 siswa satu sekolah (satu IP) mulai bersamaan di perangkat masing-masing, menyimpan, lalu sebagian
// meninggalkan halaman: semua harus berhasil dan tidak ada yang terkunci keliru.
func TestCBTPengamanMassal(t *testing.T) {
	e := newEnv(t)
	exam := e.id(`SELECT id FROM exams LIMIT 1`)
	kelas := e.id(`SELECT kelas_id FROM users WHERE username='siswa001'`)
	hash, _ := hashPassword("siswa123")
	const n = 300
	for i := 0; i < n; i++ {
		e.app.db.Exec(`INSERT INTO users (username, password_hash, nama_lengkap, role, kelas_id, status, created_at) VALUES (?,?,?,?,?,?,?)`,
			fmt.Sprintf("massal%03d", i), hash, fmt.Sprintf("Siswa %d", i), "siswa", kelas, "aktif", nowStr())
	}
	klien := make([]*client, n)
	for i := range klien {
		klien[i] = e.login(fmt.Sprintf("massal%03d", i), "siswa123")
		klien[i].perangkat = fmt.Sprintf("perangkat-massal-%06d", i)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	gagal := []string{}
	sem := make(chan struct{}, 100)
	mulai := time.Now()
	for i, c := range klien {
		wg.Add(1)
		go func(i int, c *client) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			catat := func(apa string, code int, b []byte) {
				mu.Lock()
				gagal = append(gagal, fmt.Sprintf("%d %s: %d %s", i, apa, code, b))
				mu.Unlock()
			}
			if code, b := mulaiCBT(t, c, exam); code != 200 {
				catat("mulai", code, b)
				return
			}
			if code, b := c.do("POST", fmt.Sprintf("/api/cbt/%d/save", exam), map[string]any{"answers": map[string]string{}}); code != 200 {
				catat("simpan", code, b)
			}
			if i%3 == 0 {
				if code, b := c.do("POST", fmt.Sprintf("/api/cbt/%d/pelanggaran", exam), map[string]any{"jenis": "keluar", "detik": 3}); code != 200 {
					catat("lapor", code, b)
				}
			}
			if code, b := c.do("POST", fmt.Sprintf("/api/cbt/%d/submit", exam), map[string]any{"answers": map[string]string{}}); code != 200 {
				catat("kirim", code, b)
			}
		}(i, c)
	}
	wg.Wait()
	t.Logf("%d siswa mulai+simpan+kirim dalam %v", n, time.Since(mulai))
	if len(gagal) > 0 {
		t.Fatalf("%d permintaan gagal, mis. %s", len(gagal), gagal[0])
	}
	var kunci int
	e.app.db.QueryRow(`SELECT COUNT(*) FROM exam_attempts WHERE exam_id=? AND terkunci=1`, exam).Scan(&kunci)
	if kunci != 0 {
		t.Errorf("%d siswa terkunci keliru", kunci)
	}
}

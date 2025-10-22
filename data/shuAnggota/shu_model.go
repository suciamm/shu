package shuAnggota

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"shu-calculator/data/config"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)
func isLeapYear(year int) bool {
	return (year%4 == 0 && year%100 != 0) || (year%400 == 0)
}

func GetSHU(w http.ResponseWriter, r *http.Request) {
	//log.Println("MODEL GET DATA RISK ANGGOTA")

	var shus []ViewSHU

	// Query ke database
	rows, err := config.DBUserManajemen.Query("SELECT id_shu, nama_shu, persentase FROM sp_shu")
	if err != nil {
		http.Error(w, "Gagal mengambil data dari database", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// Iterasi data hasil query
	for rows.Next() {
		var shu ViewSHU
		if err := rows.Scan(&shu.ID, &shu.NamaSHU, &shu.Persentase); err != nil {
			http.Error(w, "Gagal membaca data SHU", http.StatusInternalServerError)
			return
		}
		shus = append(shus, shu)
	}

	// Periksa error saat iterasi rows
	if err := rows.Err(); err != nil {
		http.Error(w, "Terjadi kesalahan saat mengambil data SHU", http.StatusInternalServerError)
		return
	}

	// Log untuk debugging
	log.Printf("shu Data ditemukan: %+v\n", shus)

	// Kirim response dalam format JSON
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(shus); err != nil {
		http.Error(w, "Gagal mengirimkan data dalam format JSON", http.StatusInternalServerError)
	}
}

func Get_M(w http.ResponseWriter, r *http.Request) {
	type ViewM struct {
		IDUser                   int       `json:"id_user"`
		NamaLengkap              string    `json:"nama_lengkap"`
		TanggalPersetujuan       time.Time `json:"tanggal_persetujuan"`
		TotalSimpananPribadi     float64   `json:"total_simpanan_pribadi"`
		TotalSimpananKeseluruhan float64   `json:"total_simpanan_keseluruhan"`
		M                        int       `json:"m_value"`
		DaysInYear               int       `json:"n_value"`
		LeapYear                 bool      `json:"leap_year"`
		Year                     int       `json:"year"`
		TanggalHariIni           time.Time `json:"tanggal_hari_ini"`
		RataRataSimpanan         float64   `json:"rata_rata_simpanan"` // <-- field baru
	}

	var mList []ViewM

	rows, err := config.DBUserManajemen.Query(`
        SELECT
        ud.fk_user,
        ud.nama_lengkap,
        ud.tanggal_persetujuan,
        COALESCE(SUM(sad.jumlah_bayar), 0) AS total_simpanan,
        gt.grand_total
        FROM users_details ud
        LEFT JOIN sp_simpanan_anggota_details sad
        ON sad.id_user = ud.fk_user
        LEFT JOIN sp_simpanan_anggota sa
        ON sad.id_sa = sa.id_sa
            AND sa.status = 'approved'
        CROSS JOIN (
            SELECT COALESCE(SUM(sad2.jumlah_bayar), 0) AS grand_total
            FROM sp_simpanan_anggota_details sad2
            JOIN sp_simpanan_anggota sa2
            ON sad2.id_sa = sa2.id_sa
            WHERE sa2.status = 'approved'
        ) gt
        WHERE ud.tanggal_persetujuan IS NOT NULL
        GROUP BY ud.fk_user, ud.nama_lengkap, ud.tanggal_persetujuan, gt.grand_total
        ORDER BY ud.fk_user;
    `)
	if err != nil {
		log.Printf("query error: %v", err)
		http.Error(w, "Gagal mendapatkan data anggota", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// Prepare current time in Asia/Jakarta
	loc, locErr := time.LoadLocation("Asia/Jakarta")
	if locErr != nil {
		log.Printf("warning: gagal load location Asia/Jakarta: %v, fallback ke UTC", locErr)
		loc = time.UTC
	}
	now := time.Now().In(loc)

	for rows.Next() {
		var idUser int
		var tglStr string
		var namaLengkap string
		var totalSimpanan float64
		var totalSimpananKeseluruhan float64

		if err := rows.Scan(&idUser, &namaLengkap, &tglStr, &totalSimpanan, &totalSimpananKeseluruhan); err != nil {
			log.Printf("scan error: %v", err)
			http.Error(w, "Gagal membaca data anggota (scan error)", http.StatusInternalServerError)
			return
		}

		// Parse string ke time.Time
		tanggalPersetujuan, err := time.Parse("2006-01-02 15:04:05", tglStr)
		if err != nil {
			log.Printf("parse time error untuk user %d: %v", idUser, err)
			// skip row jika parsing gagal
			continue
		}

		// Hitung hari ke-berapa dalam tahun
		m := tanggalPersetujuan.YearDay()

		// Ambil tahun
		tahun := tanggalPersetujuan.Year()

		// Cek tahun kabisat
		leap := isLeapYear(tahun)
		daysInYear := 365
		if leap {
			daysInYear = 366
		}

		// Hitung rata-rata (hindari pembagian nol)
		var rata float64
		if totalSimpananKeseluruhan > 0 {
			rata = totalSimpanan / totalSimpananKeseluruhan
		} else {

			rata = 0
		}

		mList = append(mList, ViewM{
			IDUser:                   idUser,
			NamaLengkap:              namaLengkap,
			TanggalPersetujuan:       tanggalPersetujuan,
			TotalSimpananPribadi:     totalSimpanan,
			TotalSimpananKeseluruhan: totalSimpananKeseluruhan,
			M:                        m,
			DaysInYear:               daysInYear,
			LeapYear:                 leap,
			Year:                     tahun,
			TanggalHariIni:           now,
			RataRataSimpanan:         rata,
		})
	}

	if err := rows.Err(); err != nil {
		log.Printf("iteration error: %v", err)
		http.Error(w, "Terjadi kesalahan saat mengambil data anggota", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(mList); err != nil {
		log.Printf("encode error: %v", err)
		http.Error(w, "Gagal mengirimkan data dalam format JSON", http.StatusInternalServerError)
	}
}

func SaveDataHasilUsaha(ka SHUPendapatanRequest) error {
	tx, err := config.DBUserManajemen.Begin()
	if err != nil {
		return fmt.Errorf("gagal memulai transaksi: %v", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			log.Printf("Transaksi dibatalkan karena panic: %v", p)
			panic(p)
		} else if err != nil {
			_ = tx.Rollback()
			log.Printf("Transaksi dibatalkan karena error: %v", err)
		}
	}()

	// Simpan ke sp_hu_total
	queryTotal := `
		INSERT INTO sp_hu_total (tanggal_pendapatan, nama_pendapatan, total_pendapatan)
		VALUES (?, ?, ?)
	`
	resultTotal, err := tx.Exec(queryTotal, ka.TanggalPendapatan, ka.NamaSumber, ka.TotalPendapatan)
	if err != nil {
		return fmt.Errorf("gagal insert ke sp_hu_total: %v", err)
	}

	// Ambil ID
	idSHUTotal, err := resultTotal.LastInsertId()
	if err != nil {
		return fmt.Errorf("gagal ambil ID sp_hu_total: %v", err)
	}

	// Ambil tanggal_pendapatan
	var tanggalPendapatan string
	err = tx.QueryRow("SELECT tanggal_pendapatan FROM sp_hu_total WHERE id = ?", idSHUTotal).
		Scan(&tanggalPendapatan)
	if err != nil {
		return fmt.Errorf("gagal ambil tanggal_pendapatan: %v", err)
	}

	// Ambil data persentase SHU
	rowsSHU, err := tx.Query("SELECT id_shu, nama_shu, persentase FROM sp_shu")
	if err != nil {
		return fmt.Errorf("gagal query sp_shu: %v", err)
	}

	type shuItem struct {
		ID         int
		Nama       string
		Persentase float64
	}
	var shuItems []shuItem

	for rowsSHU.Next() {
		var item shuItem
		if err := rowsSHU.Scan(&item.ID, &item.Nama, &item.Persentase); err != nil {
			rowsSHU.Close()
			return fmt.Errorf("gagal scan data sp_shu: %v", err)
		}
		shuItems = append(shuItems, item)
	}
	if err := rowsSHU.Err(); err != nil {
		rowsSHU.Close()
		return fmt.Errorf("iterasi sp_shu error: %v", err)
	}
	rowsSHU.Close() // ✅ tutup sebelum query/prepare lain

	// Insert pembagian SHU
	stmtPembagian, err := tx.Prepare(`
		INSERT INTO sp_shu_pembagian (id_hu_total, fk_shu, nama_shu, persentase, jumlah_hu)
		VALUES (?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("gagal prepare insert sp_shu_pembagian: %v", err)
	}
	defer stmtPembagian.Close()

	var lastAnggotaID int64

	for _, item := range shuItems {
		jumlahHU := (item.Persentase / 100.0) * ka.TotalPendapatan
		resultPembagian, err := stmtPembagian.Exec(idSHUTotal, item.ID, item.Nama, item.Persentase, jumlahHU)
		if err != nil {
			return fmt.Errorf("gagal insert sp_shu_pembagian: %v", err)
		}
		if item.Nama == "jasa modal anggota" {
			lastAnggotaID, _ = resultPembagian.LastInsertId()
		}
	}

	// Proses SHU anggota
	err = Add_Hu2(tx, idSHUTotal, ka.TotalPendapatan, lastAnggotaID, tanggalPendapatan)
	if err != nil {
		return fmt.Errorf("gagal memproses SHU anggota: %v", err)
	}

	// Commit
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("gagal commit transaksi: %v", err)
	}

	log.Println("SHU berhasil dihitung & disimpan")
	return nil
}

func SaveDataAddPendapatanSHUTahunan(shut ShuTahunanStruct) (*SHUResponseTahunan, error) {
	// 1️⃣ Mulai transaksi database
	tx, err := config.DBUserManajemen.Begin()
	if err != nil {
		return nil, fmt.Errorf("gagal memulai transaksi: %v", err)
	}

	// 2️⃣ Rollback otomatis jika error/panic
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			log.Printf("Transaksi dibatalkan karena panic: %v", p)
			panic(p)
		} else if err != nil {
			_ = tx.Rollback()
			log.Printf("Transaksi dibatalkan karena error: %v", err)
		}
	}()

	// 3️⃣ Siapkan periode tahun awal & akhir
	periodeStart := fmt.Sprintf("%s-01-01", shut.PeriodeAwal)
	periodeEnd := fmt.Sprintf("%s-12-31", shut.PeriodeAkhir)

	log.Println("=== DEBUG: Periode ===")
	log.Println("Periode Start:", periodeStart)
	log.Println("Periode End:", periodeEnd)

	// 4️⃣ Simpan data SHU total tahunan ke tabel sp_shu_total
	queryTotal := `
        INSERT INTO sp_shu_total 
            (periode_start, periode_end, nama_pendapatan, jumlah_shu, tanggal_pengajuan, email_penginput, fk_flows)
        VALUES (?, ?, ?, ?, CONVERT_TZ(NOW(), @@session.time_zone, '+07:00'), ?, ?)
    `
	_, err = tx.Exec(queryTotal,
		periodeStart,
		periodeEnd,
		shut.NamaPendapatan,
		decimal.NewFromFloat(shut.TotalPendapatan).String(),
		shut.Email,
		84, // contoh fk_flows
	)
	if err != nil {
		return nil, fmt.Errorf("gagal insert ke sp_shu_total: %v", err)
	}

	var idSHUTotal int64
	/* Mengambil ID yang baru saja di-generate dari operasi INSERT sebelumnya. */
	err = tx.QueryRow("SELECT LAST_INSERT_ID()").Scan(&idSHUTotal)
	if err != nil {
		return nil, fmt.Errorf("gagal mendapatkan ID terakhir dari sp_shu_total: %v", err) /* Jika true (err != nil), transaksi Rollback dan mengembalikan error. */
	}
	log.Println("ID SHU Total baru:", idSHUTotal)

	// 5️⃣ Ambil data referensi
	tahunStr := shut.PeriodeAwal

	users, err := GetUserKoperasi()
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil data user: %v", err)
	}
	if len(users) == 0 {
		return nil, fmt.Errorf("tidak ada user ditemukan")
	}

	totalSHUKoperasi := shut.TotalPendapatan

	// Ambil persentase SHU
	var persJasaModalAnggota, persDanaCadangan float64
	queryPersen := `
        SELECT
            MAX(CASE WHEN nama_shu = 'jasa modal anggota' THEN persentase END),
            MAX(CASE WHEN nama_shu = 'dana cadangan' THEN persentase END)
        FROM sp_shu
        WHERE nama_shu IN ('jasa modal anggota', 'dana cadangan')
    `
	err = tx.QueryRow(queryPersen).Scan(&persJasaModalAnggota, &persDanaCadangan)
	if err != nil {
		return nil, fmt.Errorf("gagal ambil persentase SHU: %v", err)
	}

	log.Printf("Persentase Jasa Modal Anggota: %.2f%% | Dana Cadangan: %.2f%%", persJasaModalAnggota, persDanaCadangan)

	// 6️⃣ Hitung SHU per user
	var responses []SHUResponseUserTahunan

	for _, user := range users {
		var status_shu_jasa, status_shu_cadangan bool
		idUser := int(user["id_user"].(int))
		namaLengkap := user["nama_lengkap"].(string)
		log.Printf("\n=== MULAI HITUNG USER: %s (ID %d) ===", namaLengkap, idUser)

		var hasilUsaha2 float64 // ✅ dideklarasikan di luar blok, biar bisa dipakai di luar if/loop

		hasilUsahaList, err := GetHasilUsaha(tahunStr)
		if err != nil {
			return nil, fmt.Errorf("gagal mengambil hasil usaha: %v", err)
		}

		var Hu_all, hasilUsaha1 float64
		Hu_all = 0
		hasilUsaha1 = 0

		totalHasilUsahaAll, err := GetHasilUsahaAll(tahunStr)
		if err != nil {
			return nil, fmt.Errorf("gagal mengambil hasil usaha total: %v", err)
		}
		Hu_all = totalHasilUsahaAll

		// if len(hasilUsahaList) == 0 {
		// 	return nil, fmt.Errorf("tidak ada data hasil usaha pada tahun ini")
		// }
		//cek apakah user yang sedang proses perhitungan punya dana cadangan dari transaksi tahun sebelumnya
		dca_value, err := GetDCA(idUser, tahunStr)
		if err != nil {
			return nil, fmt.Errorf("gagal mengambil hasil usaha: %v", err)
		}

		//ambil total dana cadangan koperasi sebelum tahun yang di tentukan
		dca_all, err := GetDCAAll(tahunStr)
		if err != nil {
			return nil, fmt.Errorf("gagal mengambil data total dana cadangan koperasi keseluruhan")
		}

		if len(dca_value) != 0 {
			log.Println("DENGAN DANA CADANGAN TAHUN SEBELUMNYA")
			// Ambil elemen pertama dari slice
			totalShu := dca_value[0]["total_shu"]
			// Kalau mau pastiin dalam bentuk float64
			dcaFloat := toFloat64(totalShu)

			for a, hasilUsahaItem := range hasilUsahaList {
				M_value := toFloat64(hasilUsahaItem["m_value"])
				Hu_m := toFloat64(hasilUsahaItem["total_pendapatan"])
				tanggalPendapatan := hasilUsahaItem["tanggal_pendapatan"].(string)

				RValueList, err := GetRValue(idUser, tanggalPendapatan)
				if err != nil {
					return nil, fmt.Errorf("gagal mengambil RValue user %d: %v", idUser, err)
				}

				var R_m float64
				if len(RValueList) > 0 {
					R_m = toFloat64(RValueList[0]["total_simpanan"])
				}

				TSK_m, err := GetTSK(tanggalPendapatan)
				if err != nil {
					return nil, fmt.Errorf("gagal mengambil total simpanan koperasi: %v", err)
				}

				// ==========================
				// 🔍 LOG DETAIL PERHITUNGAN
				// ==========================
				log.Println("-------------------------------------------")
				log.Printf("🧮 Perhitungan #%d untuk user: %s (ID %d)", a+1, namaLengkap, idUser)
				log.Printf("Tanggal Pendapatan: %s", tanggalPendapatan)
				log.Printf("Nilai Variabel:")
				log.Printf("  DCA_Value (dana cadangan anggota) = %.6f", dcaFloat)
				log.Printf("  M_value (modal anggota)        = %.6f", M_value)
				log.Printf("  R_m (total simpanan anggota)   = %.6f", R_m)
				log.Printf("  TSK_m (total simpanan koperasi)= %.6f", TSK_m)
				log.Printf("  Hu_m (hasil usaha per periode) = %.6f", Hu_m)
				log.Printf("  Hu_all (total hasil usaha)     = %.6f", Hu_all)
				log.Printf("  DCA_all (dana cadangan anggota all) = %.6f",dca_all)

				var TSK_m2 = TSK_m + dca_all
				rumusHasil := ((M_value/M_value)*(dcaFloat/TSK_m2) + R_m/TSK_m2) * Hu_m
				rumusHasil2 := dcaFloat / TSK_m2
				rumushHasil3 := R_m / TSK_m2
				rumushHasil4 := rumusHasil2 + rumushHasil3

				log.Println("🧾 Rumus:")
				log.Printf(" TSK = tsk_all + dca_all")
				log.Printf(" TSK = %.6f + %.6f", TSK_m,  dca_all)
				log.Printf(" ((M_value / M_value)* ((totalShu / TSK_m) + R_m / TSK_m)) * Hu_m ")
				log.Printf("  ((%.6f / %.6f) * ((%.6f / %.6f)+ %.6f/%.6f)) * %.6f = %.6f",
					M_value, M_value, totalShu, TSK_m2, R_m, TSK_m2, Hu_m, rumusHasil)
				log.Println("DETAIL RUMUS PERHITUNGAN : ")
				log.Printf("((%.6f / %.6f) * ((%.6f) + %.6f ) * %.6f ",
					M_value, M_value, rumusHasil2, rumushHasil3, Hu_m)
				log.Printf("%.6f + %.6f = %.6f ", rumusHasil2, rumushHasil3, rumushHasil4)
				hasilUsaha1 += rumusHasil
				log.Printf("➡️ hasilUsaha1 (akumulasi sementara) = %.15f", hasilUsaha1)
				log.Println("-------------------------------------------")

			}

			log.Println("===========================================")
			log.Printf("📊 REKAP HASIL PERHITUNGAN UNTUK USER: %s (ID %d)", namaLengkap, idUser)
			log.Printf("Total HU (Σ Hu_m)             : %.15f", Hu_all)
			log.Printf("Hasil Usaha1 (Σ Rumus / Hu_all): %.15f", hasilUsaha1)

			if Hu_all != 0 {
				hasilUsaha2 = hasilUsaha1 / Hu_all
			} else {
				hasilUsaha2 = 0
			}

			status_shu_cadangan = false
			status_shu_jasa = true
			log.Println("-------------------------------------------")
			log.Printf("HasilUsaha2 = HasilUsaha1 (%.15f)", hasilUsaha2)
			log.Printf("Penjelasan: HasilUsaha2 diambil langsung dari hasilUsaha1 karena sudah proporsional terhadap total hasil usaha.")
			log.Println("-------------------------------------------")

		} else {
			log.Println("TANPA DANA CADANGAN TAHUN SEBELUMNYA")
			//hasil usaha tidak ditemukan
			//HITUNG PAKAI RUMUS BIASA
			for i, hasilUsahaItem := range hasilUsahaList {
				M_value := toFloat64(hasilUsahaItem["m_value"])
				Hu_m := toFloat64(hasilUsahaItem["total_pendapatan"])
				tanggalPendapatan := hasilUsahaItem["tanggal_pendapatan"].(string)

				RValueList, err := GetRValue(idUser, tanggalPendapatan)
				if err != nil {
					return nil, fmt.Errorf("gagal mengambil RValue user %d: %v", idUser, err)
				}

				var R_m float64
				if len(RValueList) > 0 {
					R_m = toFloat64(RValueList[0]["total_simpanan"])
				}

				TSK_m, err := GetTSK(tanggalPendapatan)
				if err != nil {
					return nil, fmt.Errorf("gagal mengambil total simpanan koperasi: %v", err)
				}

				// ==========================
				// 🔍 LOG DETAIL PERHITUNGAN
				// ==========================
				log.Println("-------------------------------------------")
				log.Printf("🧮 Perhitungan #%d untuk user: %s (ID %d)", i+1, namaLengkap, idUser)
				log.Printf("Tanggal Pendapatan: %s", tanggalPendapatan)
				log.Printf("Nilai Variabel:")
				log.Printf("  M_value (modal anggota)        = %.6f", M_value)
				log.Printf("  R_m (total simpanan anggota)   = %.6f", R_m)
				log.Printf("  TSK_m (total simpanan koperasi)= %.6f", TSK_m)
				log.Printf("  Hu_m (hasil usaha per periode) = %.6f", Hu_m)
				log.Printf("  Hu_all (total hasil usaha)     = %.6f", Hu_all)

				rumusHasil := (M_value / M_value) * (R_m / TSK_m) * Hu_m
				log.Println("🧾 Rumus:")
				log.Printf("  (M_value / M_value) * (R_m / TSK_m) * Hu_m")
				log.Printf("  (%.6f / %.6f) * (%.6f / %.6f) * %.6f = %.6f",
					M_value, M_value, R_m, TSK_m, Hu_m, rumusHasil)

				hasilUsaha1 += rumusHasil
				log.Printf("➡️ hasilUsaha1 (akumulasi sementara) = %.15f", hasilUsaha1)
				log.Println("-------------------------------------------")
			}

			log.Println("===========================================")
			log.Printf("📊 REKAP HASIL PERHITUNGAN UNTUK USER: %s (ID %d)", namaLengkap, idUser)
			log.Printf("Total HU (Σ Hu_m)             : %.15f", Hu_all)
			log.Printf("Hasil Usaha1 (Σ Rumus / Hu_all): %.15f", hasilUsaha1)

			if Hu_all != 0 {
				hasilUsaha2 = hasilUsaha1 / Hu_all
			} else {
				log.Println("HASIL USAHA ALL NYA NOLLL ")
				hasilUsaha2 = 0
			}

			status_shu_cadangan = true
			status_shu_jasa = false

			log.Println("-------------------------------------------")
			log.Printf("HasilUsaha2 = HasilUsaha1 (%.15f)", hasilUsaha2)
			log.Printf("Penjelasan: HasilUsaha2 diambil langsung dari hasilUsaha1 karena sudah proporsional terhadap total hasil usaha.")
			log.Println("-------------------------------------------")
		}

		// =================================================
		// 💰 PERHITUNGAN BAGI HASIL BERDASARKAN HASIL USAHA
		// =================================================

		// 💰 JASA MODAL ANGGOTA
		shuJasaModal := hasilUsaha2 * totalSHUKoperasi * (persJasaModalAnggota / 100)
		shuJasaModalRounded := decimal.NewFromFloat(shuJasaModal)
		log.Println("💰 [JASA MODAL ANGGOTA]")
		log.Printf("Rumus: HasilUsaha2 * TotalSHU * PersentaseJasaModal")
		log.Printf("       %.15f * %.15f * %.2f%% = %.15f",
			hasilUsaha2, totalSHUKoperasi, persJasaModalAnggota, shuJasaModal)
		log.Printf("➡️ Hasil Akhir (dibulatkan): %.15f", shuJasaModalRounded.InexactFloat64())

		responses = append(responses, SHUResponseUserTahunan{
			IDUser:          idUser,
			TotalSHUTahunan: shut.TotalPendapatan,
			PeriodeStart:    shut.PeriodeAwal,
			PeriodeEnd:      shut.PeriodeAkhir,
			SHUAnggota:      shuJasaModalRounded.InexactFloat64(),
			Jenis:           "jasa modal anggota",
		})

		/* Menyimpan hasil alokasi Dana Cadangan ke tabel sp_shu_cadangan_tahunan. */
		_, err = tx.Exec(`
            INSERT INTO sp_shu_anggota_tahunan
                (id_user, id_shu_total, periode_start, periode_end, nama_pendapatan, jumlah_shu, status_shu)
            VALUES (?, ?, ?, ?, ?, ?, ?)`,
			idUser, idSHUTotal, periodeStart, periodeEnd, shut.NamaPendapatan, shuJasaModalRounded.StringFixed(2), status_shu_jasa,
		)
		if err != nil {
			return nil, fmt.Errorf("gagal insert sp_shu_cadangan_tahunan: %v", err) /* Jika true (err != nil), transaksi Rollback. */
		}
		log.Println("-------------------------------------------")

		// 💰 DANA CADANGAN
		shuDanaCadangan := hasilUsaha2 * totalSHUKoperasi * (persDanaCadangan / 100)
		shuDanaCadanganRounded := decimal.NewFromFloat(shuDanaCadangan)
		log.Println("💰 [DANA CADANGAN]")
		log.Printf("Rumus: HasilUsaha2 * TotalSHU * PersentaseDanaCadangan")
		log.Printf("       %.15f * %.15f * %.2f%% = %.15f",
			hasilUsaha2, totalSHUKoperasi, persDanaCadangan, shuDanaCadangan)
		log.Printf("➡️ Hasil Akhir (dibulatkan): %.15f", shuDanaCadanganRounded.InexactFloat64())

		responses = append(responses, SHUResponseUserTahunan{
			IDUser:          idUser,
			TotalSHUTahunan: shut.TotalPendapatan,
			PeriodeStart:    shut.PeriodeAwal,
			PeriodeEnd:      shut.PeriodeAkhir,
			SHUAnggota:      shuDanaCadanganRounded.InexactFloat64(),
			Jenis:           "dana cadangan",
		})

		/* Menyimpan hasil alokasi Dana Cadangan ke tabel sp_shu_cadangan_tahunan. */
		_, err = tx.Exec(`
            INSERT INTO sp_shu_cadangan_tahunan
                (id_user, id_shu_total, periode_start, periode_end, nama_pendapatan, jumlah_shu, status_shu)
            VALUES (?, ?, ?, ?, ?, ?, ?)`,
			idUser, idSHUTotal, periodeStart, periodeEnd, shut.NamaPendapatan, shuDanaCadanganRounded.StringFixed(2), status_shu_cadangan,
		)
		if err != nil {
			return nil, fmt.Errorf("gagal insert sp_shu_cadangan_tahunan: %v", err) /* Jika true (err != nil), transaksi Rollback. */
		}

		log.Println("===========================================")
		log.Printf("✅ SELESAI HITUNG USER: %s (ID %d)", namaLengkap, idUser)
		log.Println("===========================================\n")
	}

	// 8️⃣ Siapkan response
	resp := &SHUResponseTahunan{
		Message:      "Data berhasil disimpan",
		TotalSHU:     shut.TotalPendapatan,
		PeriodeAwal:  shut.PeriodeAwal,
		PeriodeAkhir: shut.PeriodeAkhir,
		Data:         responses,
	}
	// ✅ commit transaksi
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("gagal commit transaksi: %v", err)
	}
	log.Println("✅ Semua perhitungan selesai disimpan.")

	return resp, nil
}

func GetDataSHU(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Query untuk mengambil data SHU
	query := `
		SELECT 
			tanggal_pendapatan, 
			nama_pendapatan, 
			total_pendapatan,
            status
		FROM sp_hu_total
	`
	rows, err := config.DBUserManajemen.Query(query)
	if err != nil {
		http.Error(w, `{"error": "Gagal mengambil data SHU"}`, http.StatusInternalServerError)
		log.Printf("Error executing query: %v", err)
		return
	}
	defer rows.Close()

	var results []GetSHUData2
	for rows.Next() {
		var shuData GetSHUData2
		if err := rows.Scan(&shuData.TanggalPendapatan, &shuData.NamaPendapatan, &shuData.TotalPendapatan, &shuData.Status); err != nil {
			http.Error(w, `{"error": "Gagal memproses data SHU"}`, http.StatusInternalServerError)
			log.Printf("Error scanning row: %v", err)
			return
		}
		results = append(results, shuData)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, `{"error": "Error iterating over rows"}`, http.StatusInternalServerError)
		log.Printf("Row iteration error: %v", err)
		return
	}

	if len(results) == 0 {
		http.Error(w, `{"message": "Tidak ada data SHU ditemukan"}`, http.StatusNotFound)
		return
	}

	if err := json.NewEncoder(w).Encode(results); err != nil {
		http.Error(w, `{"error": "Gagal mengirimkan respons"}`, http.StatusInternalServerError)
		log.Printf("Error encoding JSON response: %v", err)
		return
	}
}

func GetLogSHU(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	//query untuk mengambil data shu per anggota
	query := `
		SELECT ap.id_user, ap.tanggal_pendapatan, ap.simpanan_user, ap.simpanan_koperasi, ap.m_value, ap.n_value, ap.r_value AS rasio_simpanan, ap.hu_m AS hasil_usaha, ap.jumlah_hu_harian 
		FROM sp_shu_anggota ap 
		LEFT JOIN sp_shu_pembagian b ON ap.id_shu_pembagian = b.id
		WHERE b.nama_shu = 'jasa modal anggota'
		ORDER BY ap.tanggal_pendapatan DESC
	`
	rows, err := config.DBUserManajemen.Query(query)
	if err != nil {
		http.Error(w, `{"error": "Gagal mengambil data log SHU"}`, http.StatusInternalServerError)
		log.Printf("Error executing query: %v", err)
		return
	}

	defer rows.Close()
	var results []ViewSHUByUserStruct2
	for rows.Next() {
		var logSHU ViewSHUByUserStruct2
		if err := rows.Scan(&logSHU.IDUser, &logSHU.TanggalPendapatan, &logSHU.Simpanan_user, &logSHU.SimpananKoperasi, &logSHU.MValue, &logSHU.NValue, &logSHU.RasioSimpanan, &logSHU.HasilUsaha, &logSHU.JumlahSHU); err != nil {
			http.Error(w, `{"error": "Gagal memproses data log SHU"}`, http.StatusInternalServerError)
			log.Printf("Error scanning row: %v", err)
			return
		}
		results = append(results, logSHU)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, `{"error": "Error iterating over rows"}`, http.StatusInternalServerError)
		log.Printf("Row iteration error: %v", err)
		return
	}

	if len(results) == 0 {
		http.Error(w, `{"message": "Tidak ada data SHU ditemukan"}`, http.StatusNotFound)
		return
	}

	if err := json.NewEncoder(w).Encode(results); err != nil {
		http.Error(w, `{"error": "Gagal mengirimkan respons"}`, http.StatusInternalServerError)
		log.Printf("Error encoding JSON response: %v", err)
		return
	}
}

func TotalHuAllUser(w http.ResponseWriter, r *http.Request) {
	// 1. Set header dan status kode respons
	w.Header().Set("Content-Type", "application/json")

	// 2. Tentukan query SQL
	query := `
        SELECT
            spa.id_user,
            SUM(spa.jumlah_hu_harian) AS total_shu,
            SUM(op.total_pendapatan) AS total_pendapatan
        FROM sp_shu_anggota spa
        LEFT JOIN users_details ud ON ud.fk_user = spa.id_user
        LEFT JOIN sp_hu_total op ON op.id = spa.id_hu_total
        GROUP BY spa.id_user
    `

	// 3. Eksekusi query
	rows, err := config.DBUserManajemen.Query(query)
	if err != nil {
		log.Printf("Error executing query: %v", err)
		http.Error(w, `{"error": "Gagal mengambil data total SHU"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// 4. Siapkan struktur data untuk menampung hasil
	var results []struct {
		IDUser          int     `json:"id_user"`
		TotalSHU        float64 `json:"total_shu"`
		TotalPendapatan float64 `json:"total_pendapatan"`
	}

	// 5. Iterasi hasil query
	for rows.Next() {
		var result struct {
			IDUser          int     `json:"id_user"`
			TotalSHU        float64 `json:"total_shu"`
			TotalPendapatan float64 `json:"total_pendapatan"`
		}
		if err := rows.Scan(&result.IDUser, &result.TotalSHU, &result.TotalPendapatan); err != nil {
			log.Printf("Error scanning row: %v", err)
			http.Error(w, `{"error": "Gagal memproses data"}`, http.StatusInternalServerError)
			return
		}
		results = append(results, result)
	}

	// 6. Cek jika ada error selama iterasi
	if err := rows.Err(); err != nil {
		log.Printf("Error during rows iteration: %v", err)
		http.Error(w, `{"error": "Gagal memproses data"}`, http.StatusInternalServerError)
		return
	}

	// 7. Encode hasil ke JSON dan kirim respons
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(results); err != nil {
		log.Printf("Error encoding response: %v", err)
		// Tidak perlu mengirim http.Error lagi karena header sudah terkirim
	}
}

func GetPerolehanSHUCadanganHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	data, err := GetTotalSHUCadanganPerUser()
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%v"}`, err), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Total SHU cadangan per user berhasil diambil",
		"data":    data,
	})
}

func GetDetailSHUCadanganHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Ambil parameter id_user dari URL
	idUserStr := r.URL.Query().Get("id_user")
	if idUserStr == "" {
		http.Error(w, `{"error":"id_user harus diisi"}`, http.StatusBadRequest)
		return
	}

	idUser, err := strconv.Atoi(idUserStr)
	if err != nil {
		http.Error(w, `{"error":"id_user tidak valid"}`, http.StatusBadRequest)
		return
	}

	data, err := GetDetailSHUCadanganByUser(idUser)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%v"}`, err), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": fmt.Sprintf("Detail SHU cadangan user %d berhasil diambil", idUser),
		"data":    data,
	})
}

func SaveDataSimpanan(simpanan SimpananRequestStruct) error {
	tx, err := config.DBUserManajemen.Begin()
	if err != nil {
		log.Println("Gagal memulai transaksi:", err)
		return fmt.Errorf("gagal memulai transaksi: %v", err)
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		} else if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	result, err := tx.Exec(`
		INSERT INTO sp_simpanan_anggota (jenis_simpanan, status, id_js, fk_flows)
		VALUES ('pokok', 'approved', 1, 35)`,
	)
	if err != nil {
		return fmt.Errorf("failed to insert into sp_simpanan_anggota: %v", err)
	}

	idSa, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to retrieve last insert id: %v", err)
	}

	// Perbaikan kode_transaksi: gunakan dari request jika ada, jika tidak generate baru
	kodeTransaksi := simpanan.KodeTransaksi
	if kodeTransaksi == "" {
		kodeTransaksi = fmt.Sprintf("TRX-%d", time.Now().UnixNano())
	}

	_, err = tx.Exec(`
		INSERT INTO sp_simpanan_anggota_details
		(tanggal_transaksi, kode_transaksi, jenis_simpanan, jumlah_bayar, tanggal_persetujuan, id_sa, id_srk, id_user)
		VALUES (?, ?, 'pokok', ?, ?, ?, 1, ?)`,
		simpanan.TanggalTransaksi, kodeTransaksi, simpanan.JumlahBayar, simpanan.TanggalTransaksi, idSa, simpanan.UserID)
	if err != nil {
		return fmt.Errorf("failed to insert into sp_simpanan_anggota_details: %v", err)
	}

	return err
}

func GetSHUJasaAnggotaAll(w http.ResponseWriter, r *http.Request) {
	tahunPilihan := r.URL.Query().Get("tahun")
	if tahunPilihan == "" {
		http.Error(w, `{"error": "Parameter 'tahun' wajib diisi"}`, http.StatusBadRequest)
		return
	}
	if _, err := strconv.Atoi(tahunPilihan); err != nil {
		http.Error(w, `{"error": "Parameter 'tahun' tidak valid"}`, http.StatusBadRequest)
		return
	}

	// Ambil semua hasil usaha untuk tahun tersebut (urut tanggal)
	rows, err := config.DBUserManajemen.Query(`
		SELECT
			tanggal_pendapatan,
			nama_pendapatan,
			total_pendapatan
		FROM sp_hu_total
		WHERE EXTRACT(YEAR FROM tanggal_pendapatan) = ?
		ORDER BY tanggal_pendapatan ASC
	`, tahunPilihan)

	if err != nil {
		log.Println("Query sp_hu_total error:", err)
		http.Error(w, "Gagal mengambil data hasil usaha", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// helper values
	totalHari := TotalDaysInYear(tahunPilihan)

	// ambil TSK (total simpanan koperasi sampai akhir tahun)
	tskValue, err := GetTSKValue(tahunPilihan)
	if err != nil {
		log.Println("GetTSKValue error:", err)
		// kita continue dengan tskValue=0 (akan dicegah pembagian nol)
		tskValue = 0
	}

	// ambil DCA per user (dana cadangan anggota) selama tahun
	dcaMap, err := GetAllDCA(tahunPilihan)
	if err != nil {
		log.Println("GetAllDCA error:", err)
		dcaMap = map[int]float64{}
	}

	// map hasil SHU per user
	shuPerUser := make(map[int]*SHUPerUser)

	for rows.Next() {
		var tanggalPendapatan string
		var namaPendapatan sql.NullString
		var totalPendapatan sql.NullFloat64

		if err := rows.Scan(&tanggalPendapatan, &namaPendapatan, &totalPendapatan); err != nil {
			log.Println("scan sp_hu_total error:", err)
			continue
		}
		// jika total pendapatan 0 -> skip
		if !totalPendapatan.Valid || totalPendapatan.Float64 == 0 {
			continue
		}
		pendapatan := totalPendapatan.Float64
		namaUsaha := ""
		if namaPendapatan.Valid {
			namaUsaha = namaPendapatan.String
		}

		//ubah format tanggal pendapatan dari datetime ke date
		log.Println("Proses tanggal:", tanggalPendapatan, " - usaha:", namaUsaha, " - pendapatan:", pendapatan)

		// Parsing datetime ke date
		tanggalStr := strings.TrimSpace(tanggalPendapatan) // Bersihkan spasi jika ada
		tanggalPendapatanParsed, err := time.Parse("2006-01-02 15:04:05", tanggalStr)
		if err != nil {
			// Jika format datetime tidak sesuai, coba format lain (opsional)
			tanggalPendapatanParsed, err = time.Parse("2006-01-02", tanggalStr)
			if err != nil {
				log.Println("parse tanggal_pendapatan error:", err)
				continue
			}
		}

		tanggalFormatted := tanggalPendapatanParsed.Format("2006-01-02")
		log.Println("Tanggal parsed:", tanggalFormatted)

		// hitung hari ke dalam tahun (mValue)
		mValue := HitungHariKeDalamTahun2(tanggalPendapatanParsed.Format("2006-01-02"))

		// ambil total simpanan per user sampai tanggal pendapatan ini
		simpananPerUser, err := GetSimpananPerTanggal(tanggalPendapatanParsed)
		if err != nil {
			log.Println("GetSimpananPerTanggal error:", err)
			continue
		}
		if len(simpananPerUser) == 0 {
			// tidak ada anggota berdasar data simpanan -> skip
			continue
		}
		log.Printf("Total anggota dengan simpanan sampai %s: %d\n", tanggalFormatted, len(simpananPerUser))

		// buat weight per user (menggabungkan DCA + simpanan), normalisasi terhadap TSK bila memungkinkan
		normWeight := map[int]float64{}
		var totalNorm float64
		for id, sim := range simpananPerUser {
			dca := dcaMap[id] // default 0 kalau tidak ada
			w := dca + sim
			// bila ingin normalisasi terhadap total simpanan koperasi (TSK), lakukan:
			if tskValue > 0 {
				w = w / tskValue
			}
			normWeight[id] = w
			totalNorm += w
		}

		// jika semua weight = 0 -> bagi sama rata
		if totalNorm == 0 {
			nMembers := float64(len(simpananPerUser))
			for id := range simpananPerUser {
				normWeight[id] = 1.0 / nMembers
			}
			totalNorm = 1.0
		}

		// alhokasikan persen dari pendapatan untuk SHU jasa
		shuPool := pendapatan * shuJasaPercent
		dayFactor := float64(mValue) / float64(totalHari) // 0..1 (hari ke-berapa terhadap total hari tahun)
		log.Println("  mValue:", mValue, " dari total hari:", totalHari, " => dayFactor:", dayFactor)

		for id, w := range normWeight {
			share := w / totalNorm
			perUserSHU := dayFactor * share * shuPool

			// create struct jika belum ada
			if _, ok := shuPerUser[id]; !ok {
				shuPerUser[id] = &SHUPerUser{
					IDUser: id,
					// Nama:        GetUserName(id),
					TotalSHU:    0,
					DetailUsaha: []Detail{},
				}
			}
			shuPerUser[id].TotalSHU += perUserSHU
			shuPerUser[id].DetailUsaha = append(shuPerUser[id].DetailUsaha, Detail{
				Tanggal:   tanggalPendapatanParsed.Format("2006-01-02"),
				NamaUsaha: namaUsaha,
				SHUUsaha:  perUserSHU,
			})
		}
	}

	// convert map -> slice & sort (misal sort by id user)
	var result []SHUPerUser
	for _, v := range shuPerUser {
		result = append(result, *v)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].IDUser < result[j].IDUser
	})

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Println("encode response error:", err)
	}
}

func Add_Hu2(tx *sql.Tx, idSHUTotal int64, totalHU float64, lastAnggotaID int64, tanggalPendapatan string) error {
	// Ambil persentase anggota
	var idSHUAnggota int
	var persentaseAnggota float64
	err := tx.QueryRow(`SELECT id_shu, persentase FROM sp_shu WHERE nama_shu = 'jasa modal anggota'`).
		Scan(&idSHUAnggota, &persentaseAnggota)
	if err != nil {
		return fmt.Errorf("gagal query persentase anggota: %v", err)
	}

	// Ambil data user & simpanan
	rows, err := tx.Query(`
		SELECT
			ud.fk_user,
			ud.nama_lengkap,
			ud.tanggal_persetujuan,
			COALESCE(SUM(
				CASE
					WHEN sad.tanggal_persetujuan <= ? THEN sad.jumlah_bayar
					ELSE 0
				END
			), 0) AS total_simpanan_sampai_tanggal,
			gt.grand_total
		FROM users_details ud
		LEFT JOIN sp_simpanan_anggota_details sad
			ON sad.id_user = ud.fk_user
		LEFT JOIN sp_simpanan_anggota sa
			ON sad.id_sa = sa.id_sa
			AND sa.status = 'approved'
		CROSS JOIN (
			SELECT COALESCE(SUM(sad2.jumlah_bayar), 0) AS grand_total
			FROM sp_simpanan_anggota_details sad2
			JOIN sp_simpanan_anggota sa2
				ON sad2.id_sa = sa2.id_sa
			WHERE sa2.status = 'approved'
			AND sad2.tanggal_persetujuan <= ?
		) gt
		WHERE ud.tanggal_persetujuan IS NOT NULL
		GROUP BY ud.fk_user, ud.nama_lengkap, ud.tanggal_persetujuan, gt.grand_total
		ORDER BY ud.fk_user;
	`, tanggalPendapatan, tanggalPendapatan)
	if err != nil {
		return fmt.Errorf("gagal query data anggota: %v", err)
	}

	type memberData struct {
		IDUser      int
		NamaLengkap string
		TglApprove  time.Time
		Simpanan    float64
		TotalKop    float64
	}

	var members []memberData
	for rows.Next() {
		var m memberData
		var tglStr string
		if err := rows.Scan(&m.IDUser, &m.NamaLengkap, &tglStr, &m.Simpanan, &m.TotalKop); err != nil {
			rows.Close()
			return fmt.Errorf("scan error: %v", err)
		}
		m.TglApprove, _ = time.Parse("2006-01-02 15:04:05", tglStr)
		members = append(members, m)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterasi anggota error: %v", err)
	}
	rows.Close() // ✅ penting ditutup sebelum prepare statement

	if len(members) == 0 {
		return fmt.Errorf("tidak ada anggota untuk perhitungan SHU")
	}

	// Hitung total simpanan koperasi
	totalDailyProfits := members[0].TotalKop
	if totalDailyProfits <= 0 {
		return fmt.Errorf("total simpanan koperasi 0, tidak bisa hitung SHU")
	}

	// Total hari & kabisat
	totalHari := TotalDaysInCurrentYear()
	kabisat := 0
	if IsCurrentYearLeap() {
		kabisat = 1
	}

	// Prepare insert
	stmt, err := tx.Prepare(`
		INSERT INTO sp_shu_anggota (
			tanggal_pendapatan, simpanan_user, simpanan_koperasi, m_value, n_value,
			r_value, hu_m, kabisat, id_user, id_shu_pembagian, id_hu_total, id_shu, jumlah_hu_harian
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("gagal prepare insert anggota: %v", err)
	}
	defer stmt.Close()

	// Loop anggota
	for _, m := range members {
		mValue := HitungHariKeDalamTahun(tanggalPendapatan, kabisat)
		savingsRatio := 0.0
		if m.TotalKop > 0 {
			savingsRatio = m.Simpanan / m.TotalKop
		}

		contribution := savingsRatio * totalHU

		_, err := stmt.Exec(
			tanggalPendapatan,
			m.Simpanan,
			m.TotalKop,
			mValue,
			totalHari,
			savingsRatio,
			totalHU,
			kabisat,
			m.IDUser,
			lastAnggotaID,
			idSHUTotal,
			idSHUAnggota,
			contribution,
		)
		if err != nil {
			return fmt.Errorf("gagal insert SHU anggota %s: %v", m.NamaLengkap, err)
		}
	}

	return nil
}

func HitungHariKeDalamTahun(tanggalPendapatan string, kabisat int) int {
	// Coba parse dengan format lengkap terlebih dahulu
	tglPendapatan, err := time.Parse("2006-01-02 15:04:05", tanggalPendapatan)
	if err != nil {
		// Jika gagal, coba parse dengan format hanya tanggal
		tglPendapatan, err = time.Parse("2006-01-02", tanggalPendapatan)
		if err != nil {
			log.Printf("Gagal parse tanggalPendapatan %s: %v", tanggalPendapatan, err)
			return 0
		}
	}

	// Ambil tahun dari tanggalPendapatan
	tahun := tglPendapatan.Year()

	// Set tanggal awal ke 1 Januari pada tahun yang sama
	tglAwal := time.Date(tahun, time.January, 1, 0, 0, 0, 0, tglPendapatan.Location())

	// Konversi tanggalPendapatan ke tanggal tanpa waktu (00:00:00) untuk perbandingan konsisten
	tglPendap := tglPendapatan.Truncate(24 * time.Hour)

	// Jika tanggalPendapatan sebelum 1 Januari pada tahun yang sama, kembalikan 0
	if tglPendap.Before(tglAwal) {
		log.Printf("tanggalPendapatan %s sebelum 1 Januari %d, mValue = 0", tglPendap, tahun)
		return 0
	}

	// Hitung selisih hari dari 1 Januari hingga tanggalPendapatan
	days := int(tglPendap.Sub(tglAwal).Hours()/24) + 1

	// Validasi jumlah hari dengan mempertimbangkan tahun kabisat
	februariDays := 28
	if kabisat == 1 {
		februariDays = 29
	}

	// Array jumlah hari per bulan (non-kabisat sebagai default)
	daysInMonth := []int{31, februariDays, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

	// Hitung total hari maksimum dalam setahun
	maxDays := 0
	for _, days := range daysInMonth {
		maxDays += days
	}

	// Validasi jika days melebihi jumlah hari maksimum dalam setahun
	if days > maxDays {
		log.Printf("Jumlah hari %d melebihi maksimum hari dalam tahun (%d), mValue = %d", days, maxDays, maxDays)
		return maxDays
	}

	// log.Printf("Jumlah hari dari 1 Januari %d hingga %s: %d", tahun, tglPendap, days)
	return days
}


// Cek apakah tahun sekarang adalah tahun kabisat
func IsCurrentYearLeap() bool {
	year := time.Now().Year()
	return (year%4 == 0 && year%100 != 0) || (year%400 == 0)
}

// Ambil total hari di tahun sekarang
func TotalDaysInCurrentYear() int {
	if IsCurrentYearLeap() {
		return 366
	}
	return 365
}


func GetTotalSHUCadanganPerUser() ([]SHUCadanganTotal, error) {
	query := `
        SELECT 
            t.id_user,
            SUM(t.jumlah_shu) AS total_jumlah_shu_gabungan
        FROM (
            -- Bagian 1: Ambil data SHU dari tabel Cadangan
            SELECT 
                id_user,
                jumlah_shu
            FROM 
                sp_shu_cadangan_tahunan
            WHERE 
                status_shu = TRUE

            UNION ALL

            -- Bagian 2: Gabungkan dengan data SHU dari tabel Anggota
            SELECT 
                id_user,
                jumlah_shu
            FROM 
                sp_shu_anggota_tahunan
            WHERE 
                status_shu = TRUE
        ) AS t
        GROUP BY 
            t.id_user
        ORDER BY 
            t.id_user
    `

	// Karena tidak ada placeholder (?), Query dipanggil tanpa argumen tambahan
	rows, err := config.DBUserManajemen.Query(query)
	if err != nil {
		return nil, fmt.Errorf("gagal query data total SHU gabungan: %v", err)
	}
	defer rows.Close()

	var results []SHUCadanganTotal
	for rows.Next() {
		var shu SHUCadanganTotal
		// Urutan scan sesuai dengan urutan kolom di SELECT terluar: id_user, total_jumlah_shu_gabungan
		err := rows.Scan(&shu.IDUser, &shu.TotalJumlahSHU)
		if err != nil {
			return nil, fmt.Errorf("gagal scan data total SHU gabungan: %v", err)
		}
		results = append(results, shu)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterasi rows: %v", err)
	}

	return results, nil
}


func GetDetailSHUCadanganByUser(idUser int) ([]SHUCadanganDetail, error) {
	// Menggunakan UNION ALL untuk menggabungkan hasil dari dua tabel
	query := `
        SELECT 
            id, id_user, id_shu_total, periode_start, periode_end, nama_pendapatan, jumlah_shu
        FROM sp_shu_cadangan_tahunan
        WHERE id_user = ? AND status_shu = TRUE

        UNION ALL

        SELECT 
            id, id_user, id_shu_total, periode_start, periode_end, nama_pendapatan, jumlah_shu
        FROM sp_shu_anggota_tahunan
        WHERE id_user = ? AND status_shu = TRUE
        
        ORDER BY periode_start, periode_end
    `

	// Perhatikan: idUser harus diteruskan dua kali karena ada dua placeholder '?' dalam kueri UNION ALL.
	rows, err := config.DBUserManajemen.Query(query, idUser, idUser)
	if err != nil {
		return nil, fmt.Errorf("gagal query detail SHU cadangan dan anggota: %v", err)
	}
	defer rows.Close()

	var results []SHUCadanganDetail
	for rows.Next() {
		var d SHUCadanganDetail
		// Pastikan urutan dan tipe data dalam Scan() cocok dengan urutan kolom di SELECT
		err := rows.Scan(&d.ID, &d.IDUser, &d.IDSHUTotal, &d.PeriodeStart, &d.PeriodeEnd, &d.NamaPendapatan, &d.JumlahSHU)
		if err != nil {
			return nil, fmt.Errorf("gagal scan detail SHU gabungan: %v", err)
		}
		results = append(results, d)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterasi rows detail: %v", err)
	}

	return results, nil
}

func GetTSKValue(tahun string) (float64, error) {
	if tahun == "" {
		return 0, fmt.Errorf("parameter tahun wajib diisi")
	}
	tanggalAkhir := fmt.Sprintf("%s-12-31", tahun)
	var total float64
	q := `
		SELECT COALESCE(SUM(sad2.jumlah_bayar),0) AS grand_total
		FROM sp_simpanan_anggota_details sad2
		JOIN sp_simpanan_anggota sa2 ON sad2.id_sa = sa2.id_sa
		WHERE sa2.status = 'approved'
		AND sad2.tanggal_transaksi <= ?;
	`
	if err := config.DBUserManajemen.QueryRow(q, tanggalAkhir).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

// GetAllDCA: total SHU cadangan (DCA) per user untuk satu tahun
func GetAllDCA(tahun string) (map[int]float64, error) {
	tanggalAwal := fmt.Sprintf("%s-01-01", tahun)
	tanggalAkhir := fmt.Sprintf("%s-12-31", tahun)
	q := `
		SELECT 
			sct.id_user,
			COALESCE(SUM(sct.jumlah_shu), 0) AS total_shu
		FROM 
			sp_shu_cadangan_tahunan AS sct
		WHERE 
			STR_TO_DATE(sct.periode_start, '%Y-%m-%d') BETWEEN ? AND ?
		GROUP BY 
			sct.id_user;
	`
	rows, err := config.DBUserManajemen.Query(q, tanggalAwal, tanggalAkhir)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[int]float64)
	for rows.Next() {
		var id int
		var tot sql.NullFloat64
		if err := rows.Scan(&id, &tot); err != nil {
			return nil, err
		}
		if tot.Valid {
			out[id] = tot.Float64
		} else {
			out[id] = 0
		}
	}
	return out, nil
}

// GetSimpananPerTanggal: total simpanan per user sampai tanggal tertentu
func GetSimpananPerTanggal(tanggal time.Time) (map[int]float64, error) {
	q := `
		SELECT sad.id_user, COALESCE(SUM(sad.jumlah_bayar),0) as tot
		FROM sp_simpanan_anggota_details sad
		JOIN sp_simpanan_anggota sa ON sa.id_sa = sad.id_sa
		WHERE sad.tanggal_transaksi <= ?
		  AND sa.status = 'approved'
		GROUP BY sad.id_user;
	`
	rows, err := config.DBUserManajemen.Query(q, tanggal)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[int]float64)
	for rows.Next() {
		var id int
		var tot sql.NullFloat64
		if err := rows.Scan(&id, &tot); err != nil {
			return nil, err
		}
		if tot.Valid {
			out[id] = tot.Float64
		} else {
			out[id] = 0
		}
	}
	return out, nil
}


// HitungHariKeDalamTahun: ambil nomor hari di tahun (1..365/366)
func HitungHariKeDalamTahun2(tanggal string) int {
	t, err := time.Parse("2006-01-02", tanggal)
	if err != nil {
		// fallback: now
		return time.Now().YearDay()
	}
	return t.YearDay()
}

func TotalDaysInYear(tahun string) int {
	y, err := strconv.Atoi(tahun)
	if err != nil {
		return 365
	}
	if IsLeapYear(y) {
		return 366
	}
	return 365
}

// IsLeapYear: untuk int year
func IsLeapYear(year int) bool {
	if year%4 != 0 {
		return false
	}
	if year%100 != 0 {
		return true
	}
	return year%400 == 0
}

func GetDCA(id_user int, tahun string) ([]map[string]interface{}, error) {
	// Tentukan rentang tanggal untuk tahun yang diberikan
	// tanggalAwal := fmt.Sprintf("%s-01-01", tahun)
	// tanggalAkhir := fmt.Sprintf("%s-12-31", tahun)

	// Query untuk mengambil total SHU per user
	query := `
        SELECT 
            sct.id_user,
            COALESCE(SUM(sct.jumlah_shu), 0) AS total_shu
        FROM 
            sp_shu_cadangan_tahunan AS sct
        WHERE 
			 YEAR(sct.periode_start) < ?
             AND sct.id_user = ?
        GROUP BY 
            sct.id_user
    `
	rows, err := config.DBUserManajemen.Query(query, tahun, id_user)
	if err != nil {
		log.Printf("Error querying DCA: %v", err)
		return nil, fmt.Errorf("gagal mengambil data DCA: %v", err)
	}
	defer rows.Close()

	var dcaList []map[string]interface{}
	for rows.Next() {
		var idUser int
		var totalShu float64

		err := rows.Scan(&idUser, &totalShu)
		if err != nil {
			log.Printf("Error scanning DCA row: %v", err)
			return nil, fmt.Errorf("gagal membaca data DCA: %v", err)
		}

		// Buat entri untuk hasil
		dca := map[string]interface{}{
			"id_user":   idUser,
			"total_shu": totalShu,
		}
		dcaList = append(dcaList, dca)
	}

	// Cek error dari rows
	if err := rows.Err(); err != nil {
		log.Printf("Error iterating rows: %v", err)
		return nil, fmt.Errorf("gagal memproses data DCA: %v", err)
	}

	return dcaList, nil
}

func GetDCAAll(tahun string) (float64, error) {
    // Query yang sudah benar dan hanya mengembalikan satu baris/kolom
    query := `
        SELECT 
            COALESCE(SUM(sct.jumlah_shu), 0) AS total_shu
        FROM 
            sp_shu_cadangan_tahunan sct
        WHERE 
             YEAR(sct.periode_start) < ?
    `
    
    // Gunakan QueryRow() karena kita hanya mengharapkan SATU baris hasil.
    row := config.DBUserManajemen.QueryRow(query, tahun)

    var totalShu float64
    
    // Gunakan Scan() langsung pada row untuk memindahkan hasil ke variabel totalShu
    err := row.Scan(&totalShu)
    if err != nil {
        // Log error SQL lebih detail
        log.Printf("Error scanning single row for total DCA: %v", err)
        // Kembalikan error yang lebih mudah dipahami oleh pemanggil
        return 0, fmt.Errorf("gagal membaca data total dana cadangan koperasi: %w", err)
    }

    return totalShu, nil
}      

// total shu koperasi di tahun tersebut
func GetTSK(tanggal string) (float64, error) {

	// tahun, err := strconv.Atoi(tahunStr)
	// tanggalAkhir := fmt.Sprintf("%s-12-31", tahun)
	q := `
		SELECT COALESCE(SUM(sad2.jumlah_bayar),0) AS grand_total
		FROM sp_simpanan_anggota_details sad2
		JOIN sp_simpanan_anggota sa2 ON sad2.id_sa = sa2.id_sa
		WHERE sa2.status = 'approved'
		AND sad2.tanggal_transaksi <= ?;
	`
	var total_tsk float64
	if err := config.DBUserManajemen.QueryRow(q, tanggal).Scan(&total_tsk); err != nil {
		return 0, err
	}

	return total_tsk, nil
}

// total simpanan per user di tanggal terjadinya transaksi
func GetRValue(id_user int, tanggal string) ([]map[string]interface{}, error) {
	// Query untuk mengambil total simpanan per user
	query := `
        SELECT 
            sad.id_user,
            COALESCE(SUM(sad.jumlah_bayar), 0) AS total_simpanan
        FROM 
            sp_simpanan_anggota_details sad
            JOIN sp_simpanan_anggota sa ON sa.id_sa = sad.id_sa
        WHERE 
            sad.tanggal_transaksi <= ?
            AND sa.status = 'approved'
            AND sad.id_user = ?
        GROUP BY 
            sad.id_user
    `
	rows, err := config.DBUserManajemen.Query(query, tanggal, id_user)
	if err != nil {
		log.Printf("Error querying total simpanan per user: %v", err)
		return nil, fmt.Errorf("gagal mengambil data total simpanan per user: %v", err)
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var idUser int
		var totalSimpanan float64

		err := rows.Scan(&idUser, &totalSimpanan)
		if err != nil {
			log.Printf("Error scanning total simpanan row: %v", err)
			return nil, fmt.Errorf("gagal membaca data total simpanan per user: %v", err)
		}

		// Buat entri untuk hasil
		entry := map[string]interface{}{
			"id_user":        idUser,
			"total_simpanan": totalSimpanan,
		}
		results = append(results, entry)
	}

	// Cek error dari rows
	if err := rows.Err(); err != nil {
		log.Printf("Error iterating rows: %v", err)
		return nil, fmt.Errorf("gagal memproses data total simpanan: %v", err)
	}

	return results, nil
}

func GetUserKoperasi() ([]map[string]interface{}, error) {
	queryUser := `SELECT u.id, ud.nama_lengkap 
                  FROM users u 
                  LEFT JOIN users_details ud ON ud.fk_user = u.id`
	rows, err := config.DBUserManajemen.Query(queryUser)
	if err != nil {
		log.Printf("Error querying users: %v", err)
		return nil, fmt.Errorf("gagal mengambil data users: %v", err)
	}
	defer rows.Close()

	var users []map[string]interface{}
	for rows.Next() {
		var id_user int
		var nama_lengkap string
		err := rows.Scan(&id_user, &nama_lengkap)
		if err != nil {
			log.Printf("Error scanning user row: %v", err)
			return nil, fmt.Errorf("gagal membaca data users: %v", err)
		}
		user := map[string]interface{}{
			"id_user":      id_user,
			"nama_lengkap": nama_lengkap,
		}
		users = append(users, user)
	}

	return users, nil
}

func getMValue(tanggalStr string) (int, error) {
	tanggalStr = strings.TrimSpace(tanggalStr)

	// Coba parse format datetime terlebih dahulu
	tanggalParsed, err := time.Parse("2006-01-02 15:04:05", tanggalStr)
	if err != nil {
		// Jika gagal, coba format hanya tanggal (YYYY-MM-DD)
		tanggalParsed, err = time.Parse("2006-01-02", tanggalStr)
		if err != nil {
			return 0, fmt.Errorf("gagal parsing tanggal_pendapatan: %v", err)
		}
	}

	// Kembalikan nilai hari ke-berapa dalam tahun (1-365/366)
	return tanggalParsed.YearDay(), nil
}

func GetHasilUsahaAll(tahun string) (float64, error) {
	query := `
        SELECT SUM(total_pendapatan) AS total_pendapatan
        FROM sp_hu_total
        WHERE YEAR(tanggal_pendapatan) = ?
    `
	var totalPendapatanAll float64
	err := config.DBUserManajemen.QueryRow(query, tahun).Scan(&totalPendapatanAll)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("No data found for year %s", tahun)
			return 0, fmt.Errorf("tidak ada data untuk tahun %s", tahun)
		}
		log.Printf("Error querying SHU Jasa Anggota: %v", err)
		return 0, fmt.Errorf("gagal mengambil data SHU Jasa Semua Anggota: %v", err)
	}

	return totalPendapatanAll, nil
}

func GetHasilUsaha(tahun string) ([]map[string]interface{}, error) {
	query := `
        SELECT
            tanggal_pendapatan,
            nama_pendapatan,
            total_pendapatan
        FROM sp_hu_total
        WHERE YEAR(tanggal_pendapatan) = ?
        ORDER BY tanggal_pendapatan ASC
    `
	rows, err := config.DBUserManajemen.Query(query, tahun)
	if err != nil {
		log.Printf("Error querying SHU Jasa Anggota: %v", err)
		return nil, fmt.Errorf("gagal mengambil data SHU Jasa Anggota: %v", err)
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var tanggalPendapatan string
		var namaPendapatan string
		var totalPendapatan float64

		err := rows.Scan(&tanggalPendapatan, &namaPendapatan, &totalPendapatan)
		if err != nil {
			log.Printf("Error scanning SHU Jasa Anggota row: %v", err)
			return nil, fmt.Errorf("gagal membaca data SHU Jasa Anggota: %v", err)
		}

		// Hitung m_value melalui fungsi terpisah
		mValue, err := getMValue(tanggalPendapatan)
		if err != nil {
			log.Printf("Error menghitung m_value untuk tanggal %s: %v", tanggalPendapatan, err)
			continue // lewati entri ini kalau gagal
		}

		// Ambil format tanggal yang bersih (YYYY-MM-DD)
		tanggalParsed, _ := time.Parse("2006-01-02 15:04:05", strings.TrimSpace(tanggalPendapatan))
		tanggalFormatted := tanggalParsed.Format("2006-01-02")

		entry := map[string]interface{}{
			"tanggal_pendapatan": tanggalFormatted,
			"nama_pendapatan":    namaPendapatan,
			"total_pendapatan":   totalPendapatan,
			"m_value":            mValue,
		}

		results = append(results, entry)
	}

	if err := rows.Err(); err != nil {
		log.Printf("Error iterating rows: %v", err)
		return nil, fmt.Errorf("gagal memproses data SHU Jasa Anggota: %v", err)
	}

	return results, nil
}


func GetSHUCadanganByUser(w http.ResponseWriter, r *http.Request) {
	// Pastikan metode HTTP adalah GET
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	// Ambil parameter query string
	tahunStr := r.URL.Query().Get("tahun")
	if tahunStr == "" {
		http.Error(w, `{"error": "Parameter 'tahun' wajib diisi"}`, http.StatusBadRequest)
		return
	}

	// === 1️⃣ Ambil daftar user koperasi ===
	users, err := GetUserKoperasi()
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "Gagal mengambil data user: %v"}`, err), http.StatusInternalServerError)
		return
	}
	if len(users) == 0 {
		http.Error(w, `{"error": "Tidak ada user ditemukan"}`, http.StatusNotFound)
		return
	}

	// === 2️⃣ Ambil data hasil usaha koperasi (HU_m per hari) ===
	hasilUsaha, err := GetHasilUsaha(tahunStr)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "Gagal mengambil hasil usaha: %v"}`, err), http.StatusInternalServerError)
		return
	}
	if len(hasilUsaha) == 0 {
		http.Error(w, `{"error": "Tidak ada data hasil usaha pada tahun ini"}`, http.StatusNotFound)
		return
	}

	// === 3️⃣ Ambil total simpanan koperasi (TSK_m) ===
	totalTSK, err := GetTSK(tahunStr)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "Gagal mengambil total simpanan koperasi: %v"}`, err), http.StatusInternalServerError)
		return
	}

	// === 4️⃣ Ambil total SHU koperasi ===
	totalSHUKoperasi, err := GetTotalSHUKoperasi(tahunStr)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "Gagal mengambil total SHU koperasi: %v"}`, err), http.StatusInternalServerError)
		return
	}

	// === 5️⃣ Hitung SHU jasa modal per user ===
	var shuResults []map[string]interface{}

	for _, user := range users {
		idUser := user["id_user"].(int)
		namaLengkap := user["nama_lengkap"].(string)

		// Ambil DCA (Dana Cadangan Anggota) untuk user & tahun tersebut
		DCAValue, err := GetDCA(idUser, tahunStr)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "Gagal mengambil DCA user %d: %v"}`, idUser, err), http.StatusInternalServerError)
			return
		}

		var totalDCA float64
		if len(DCAValue) > 0 {
			totalDCA = DCAValue[0]["total_shu"].(float64)
		}

		var totalPerolehanUser float64
		var totalHU float64

		// Loop setiap hasil usaha koperasi (HU_m)
		for _, data := range hasilUsaha {
			HU_m := data["total_pendapatan"].(float64)
			totalHU += HU_m // untuk pembagi di akhir

			// Ambil total simpanan user pada tanggal pendapatan ini
			RValueList, err := GetRValue(idUser, data["tanggal_pendapatan"].(string))
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "Gagal mengambil RValue user %d: %v"}`, idUser, err), http.StatusInternalServerError)
				return
			}

			var R_m float64
			if len(RValueList) > 0 {
				R_m = RValueList[0]["total_simpanan"].(float64)
			}

			// Bagian dalam rumus: (R_m + DCA_y / TSK_m) * HU_m
			bagianDalam := (R_m + (totalDCA / totalTSK)) * HU_m

			// Akumulasi hasil per hari
			totalPerolehanUser += bagianDalam
		}

		// Hitung SHU anggota: (Σ bagianDalam / totalHU) × total SHU × 40%
		var shuAnggota float64
		if totalHU > 0 {
			shuAnggota = (totalPerolehanUser / totalHU) * totalSHUKoperasi * 0.4
		} else {
			shuAnggota = 0
		}

		// Simpan hasil ke array
		result := map[string]interface{}{
			"id_user":        idUser,
			"nama_lengkap":   namaLengkap,
			"shu_jasa_modal": shuAnggota,
			"dca":            totalDCA,
			"total_simpanan": totalTSK,
			"tahun":          tahunStr,
		}
		shuResults = append(shuResults, result)

		// Logging untuk debugging
		log.Printf("User %d | DCA: %.2f | TotalPerolehan: %.2f | TotalHU: %.2f | SHU: %.2f",
			idUser, totalDCA, totalPerolehanUser, totalHU, shuAnggota)
	}

	// === 6️⃣ Kirim response JSON ===
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(shuResults); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
		http.Error(w, `{"error": "Gagal mengirim response"}`, http.StatusInternalServerError)
		return
	}
}

func GetTotalSHUKoperasi(tahun string) (float64, error) {
	tanggalAwal := fmt.Sprintf("%s-01-01", tahun)
	tanggalAkhir := fmt.Sprintf("%s-12-31", tahun)
	q := `
		SELECT COALESCE(SUM(jumlah_shu), 0) AS total_shu
		FROM sp_shu_total
		WHERE STR_TO_DATE(periode_start, '%Y-%m-%d') BETWEEN ? AND ?;
	`
	var total float64
	if err := config.DBUserManajemen.QueryRow(q, tanggalAwal, tanggalAkhir).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}


// helper untuk mengubah interface{} menjadi float64 dengan aman
func toFloat64(v interface{}) float64 {
	switch val := v.(type) {
	case int:
		return float64(val)
	case int8:
		return float64(val)
	case int16:
		return float64(val)
	case int32:
		return float64(val)
	case int64:
		return float64(val)
	case uint:
		return float64(val)
	case uint8:
		return float64(val)
	case uint16:
		return float64(val)
	case uint32:
		return float64(val)
	case uint64:
		return float64(val)
	case float32:
		return float64(val)
	case float64:
		return val
	case string:
		// coba parse string ke float
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f
		}
	}
	return 0
}

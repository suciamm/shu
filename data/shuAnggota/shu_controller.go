package shuAnggota

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"shu-calculator/data/config"
)

func AddHasilUsahaHandler(w http.ResponseWriter, r *http.Request) {
	// Pastikan metode HTTP adalah POST
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	// Decode JSON request body
	var shup SHUPendapatanRequest
	// Gunakan json.NewDecoder untuk membaca langsung dari r.Body, lebih efisien
	if err := json.NewDecoder(r.Body).Decode(&shup); err != nil {
		log.Printf("Error decoding JSON: %v", err)
		http.Error(w, `{"error": "Invalid JSON format"}`, http.StatusBadRequest)
		return
	}

	// Simpan data ke DB
	err := SaveDataHasilUsaha(shup)
	if err != nil {
		log.Printf("Error saat menyimpan data SHU: %v", err)
		http.Error(w, `{"error": "Gagal menyimpan data SHU: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	// Ambil data distribusi SHU dari tabel sp_shu
	rows, err := config.DBUserManajemen.Query("SELECT id_shu, nama_shu, persentase FROM sp_shu")
	if err != nil {
		http.Error(w, `{"error":"gagal mengambil data SHU"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var pembagian []PembagianItem
	for rows.Next() {
		var id int
		var nama string
		var pers float64
		if err := rows.Scan(&id, &nama, &pers); err != nil {
			http.Error(w, `{"error":"gagal membaca data SHU"}`, http.StatusInternalServerError)
			return
		}
		jumlah := (pers / 100.0) * shup.TotalPendapatan
		pembagian = append(pembagian, PembagianItem{
			IDSHUTotal: 0, // kalau mau isi pakai LAST_INSERT_ID()
			IDSHU:      id,
			NamaSHU:    nama,
			Persentase: pers,
			JumlahSHU:  jumlah,
		})
	}

	// Build response sesuai frontend
	resp := AddHasilUsahaResponse{
		Message:   "Data berhasil disimpan",
		TotalSHU:  shup.TotalPendapatan,
		Pembagian: pembagian,
	}

	log.Printf("Response to be sent: %+v\n", resp)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func AddSimpanan(w http.ResponseWriter, r *http.Request) {
	log.Println("Memproses permintaan penambahan data Simpanan...")

	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var simpananRequest SimpananRequestStruct
	if err := json.NewDecoder(r.Body).Decode(&simpananRequest); err != nil {
		log.Printf("Error decoding JSON: %v", err)
		http.Error(w, `{"error": "Invalid JSON format"}`, http.StatusBadRequest)
		return
	}

	log.Printf("JSON yang diparsing: %+v\n", simpananRequest)

	// Panggil fungsi model untuk menyimpan data
	err := SaveDataSimpanan(simpananRequest)
	if err != nil {
		// Jika ada error saat menyimpan, kirim respons error yang jelas
		log.Printf("Gagal menyimpan data simpanan: %v", err)
		http.Error(w, fmt.Sprintf(`{"error": "Gagal menyimpan data: %v"}`, err), http.StatusInternalServerError)
		return
	}

	// Jika berhasil, kirim respons sukses
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // Status 201 Created untuk data baru

	// Kirim pesan sukses dalam format JSON
	successResponse := map[string]string{"message": "Data simpanan berhasil ditambahkan"}
	if err := json.NewEncoder(w).Encode(successResponse); err != nil {
		log.Printf("Gagal mengirimkan respons JSON: %v", err)
		http.Error(w, `{"error": "Gagal mengirimkan respons"}`, http.StatusInternalServerError)
	}
}

func AddSHUTahunan(w http.ResponseWriter, r *http.Request) {
	log.Println("Processing request to add annual SHU data...")

	// Pastikan metode HTTP adalah POST
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	// Decode JSON request body
	var shup ShuTahunanStruct
	if err := json.NewDecoder(r.Body).Decode(&shup); err != nil {
		log.Printf("Error decoding JSON: %v", err)
		http.Error(w, `{"error": "Invalid JSON format"}`, http.StatusBadRequest)
		return
	}
	log.Printf("Parsed JSON: %+v\n", shup)

	// Call the model function to save the data
	// The model function now returns a response struct or an error.
	response, err := SaveDataAddPendapatanSHUTahunan(shup)
	if err != nil {
		log.Printf("Error saving annual SHU data: %v", err)
		// Set the Content-Type header before writing the response body.
		w.Header().Set("Content-Type", "application/json")
		http.Error(w, `{"error": "Failed to save annual SHU data: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	// Send a success response in JSON format.
	// Set the status code to 201 Created.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to send JSON response: %v", err)
		// If encoding fails, log the error but don't try to send another response,
		// as headers may have already been sent.
	}
}

func DeleteAllDataHasilUsaha(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	tx, err := config.DBUserManajemen.Begin()
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "gagal memulai transaksi: %v"}`, err), http.StatusInternalServerError)
		return
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			log.Printf("Transaksi delete dibatalkan karena panic: %v", p)
			http.Error(w, fmt.Sprintf(`{"error": "panic: %v"}`, p), http.StatusInternalServerError)
			return
		} else if err != nil {
			_ = tx.Rollback()
			log.Printf("Transaksi delete dibatalkan karena error: %v", err)
		}
	}()

	log.Println("=== DEBUG: Menghapus semua data hasil usaha ===")

	// 1️⃣ Hapus data dari sp_shu_anggota terlebih dahulu (karena bisa punya FK ke sp_hu_total)
	_, err = tx.Exec(`DELETE FROM sp_shu_anggota`)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "gagal menghapus data dari sp_shu_anggota: %v"}`, err), http.StatusInternalServerError)
		return
	}
	log.Println("Data dari sp_shu_anggota berhasil dihapus.")

	// 2️⃣ Hapus data dari sp_shu_pembagian
	_, err = tx.Exec(`DELETE FROM sp_shu_pembagian`)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "gagal menghapus data dari sp_shu_pembagian: %v"}`, err), http.StatusInternalServerError)
		return
	}
	log.Println("Data dari sp_shu_pembagian berhasil dihapus.")

	// 3️⃣ Hapus data dari sp_hu_total
	_, err = tx.Exec(`DELETE FROM sp_hu_total`)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "gagal menghapus data dari sp_hu_total: %v"}`, err), http.StatusInternalServerError)
		return
	}
	log.Println("Data dari sp_hu_total berhasil dihapus.")

	// ✅ Commit transaksi
	if err = tx.Commit(); err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "gagal commit transaksi delete: %v"}`, err), http.StatusInternalServerError)
		return
	}

	log.Println("=== DEBUG: Semua data hasil usaha berhasil dihapus ===")

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message": "Semua data hasil usaha berhasil dihapus"}`))
}


func DeleteAllDataSHU(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	tx, err := config.DBUserManajemen.Begin()
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "gagal memulai transaksi: %v"}`, err), http.StatusInternalServerError)
		return
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			log.Printf("Transaksi delete SHU dibatalkan karena panic: %v", p)
			http.Error(w, fmt.Sprintf(`{"error": "panic: %v"}`, p), http.StatusInternalServerError)
			return
		} else if err != nil {
			_ = tx.Rollback()
			log.Printf("Transaksi delete SHU dibatalkan karena error: %v", err)
		}
	}()

	log.Println("=== DEBUG: Menghapus semua data SHU tahunan ===")

	// 1️⃣ Hapus data dari sp_shu_anggota_tahunan
	_, err = tx.Exec(`DELETE FROM sp_shu_anggota_tahunan`)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "gagal menghapus data dari sp_shu_anggota_tahunan: %v"}`, err), http.StatusInternalServerError)
		return
	}
	log.Println("Data dari sp_shu_anggota_tahunan berhasil dihapus.")

	// 2️⃣ Hapus data dari sp_shu_cadangan_tahunan
	_, err = tx.Exec(`DELETE FROM sp_shu_cadangan_tahunan`)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "gagal menghapus data dari sp_shu_cadangan_tahunan: %v"}`, err), http.StatusInternalServerError)
		return
	}
	log.Println("Data dari sp_shu_cadangan_tahunan berhasil dihapus.")

	// 3️⃣ Hapus data dari sp_shu_pembagian
	_, err = tx.Exec(`DELETE FROM sp_shu_pembagian`)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "gagal menghapus data dari sp_shu_pembagian: %v"}`, err), http.StatusInternalServerError)
		return
	}
	log.Println("Data dari sp_shu_pembagian berhasil dihapus.")

	// 4️⃣ Hapus data dari sp_shu_total
	_, err = tx.Exec(`DELETE FROM sp_shu_total`)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "gagal menghapus data dari sp_shu_total: %v"}`, err), http.StatusInternalServerError)
		return
	}
	log.Println("Data dari sp_shu_total berhasil dihapus.")

	// ✅ Commit transaksi
	if err = tx.Commit(); err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "gagal commit transaksi delete SHU: %v"}`, err), http.StatusInternalServerError)
		return
	}

	log.Println("=== DEBUG: Semua data SHU tahunan berhasil dihapus ===")

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message": "Semua data SHU tahunan berhasil dihapus"}`))
}

func DeleteAllDataSimpanan(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	tx, err := config.DBUserManajemen.Begin()
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{
			"error": fmt.Sprintf("gagal memulai transaksi: %v", err),
		})
		return
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			log.Printf("Transaksi delete dibatalkan karena panic: %v", p)
		}
	}()

	log.Println("=== DEBUG: Menghapus semua data simpanan ===")

	// Hapus tabel detail dulu
	if _, err := tx.Exec(`DELETE FROM sp_simpanan_anggota_details`); err != nil {
		_ = tx.Rollback()
		json.NewEncoder(w).Encode(map[string]string{
			"error": fmt.Sprintf("gagal menghapus data dari sp_simpanan_anggota_details: %v", err),
		})
		return
	}

	// Hapus tabel utama
	if _, err := tx.Exec(`DELETE FROM sp_simpanan_anggota`); err != nil {
		_ = tx.Rollback()
		json.NewEncoder(w).Encode(map[string]string{
			"error": fmt.Sprintf("gagal menghapus data dari sp_simpanan_anggota: %v", err),
		})
		return
	}

	// Commit transaksi
	if err := tx.Commit(); err != nil {
		json.NewEncoder(w).Encode(map[string]string{
			"error": fmt.Sprintf("gagal commit transaksi delete: %v", err),
		})
		return
	}

	log.Println("=== DEBUG: Semua data simpanan berhasil dihapus ===")

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Semua data simpanan berhasil dihapus",
	})
}

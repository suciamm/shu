package main

import (
	"log"
	"net/http"
	"shu-calculator/data/config"
	"shu-calculator/data/shuAnggota"

	"github.com/gorilla/mux"
)

// func proxyHandler(targetURL string) http.HandlerFunc {
//  return func(w http.ResponseWriter, r *http.Request) {
//      resp, err := http.Get(targetURL)
//      if err != nil {
//          http.Error(w, "Gagal mengambil data dari server eksternal", http.StatusBadGateway)
//          return
//      }
//      defer resp.Body.Close()
//      w.Header().Set("Content-Type", "application/json")
//      w.WriteHeader(resp.StatusCode)
//      io.Copy(w, resp.Body)
//  }
// }

func main() {
	config.ConnectDB()
	router := mux.NewRouter()

	router.HandleFunc("/api/viewSHU", shuAnggota.GetSHU).Methods("GET")
	router.HandleFunc("/api/getM", shuAnggota.Get_M).Methods("GET")
	router.HandleFunc("/api/addHasilUsaha", shuAnggota.AddHasilUsahaHandler).Methods("POST")
	router.HandleFunc("/api/addShuTahunan", shuAnggota.AddSHUTahunan).Methods("POST")
	router.HandleFunc("/api/dataSHU", shuAnggota.GetDataSHU).Methods("GET")
	router.HandleFunc("/api/logShuAll", shuAnggota.GetLogSHU).Methods("GET")
	router.HandleFunc("/api/totalHUByUser", shuAnggota.TotalHuAllUser).Methods("GET")
	router.HandleFunc("/api/perolehanSHUByUser", shuAnggota.GetPerolehanSHUCadanganHandler).Methods("GET")
	router.HandleFunc("/api/perolehanSHUByUserDetail", shuAnggota.GetDetailSHUCadanganHandler).Methods("GET")
	router.HandleFunc("/api/addSimpanan", shuAnggota.AddSimpanan).Methods("POST")
	router.HandleFunc("/api/getSHUJasaAnggotaAll", shuAnggota.GetSHUJasaAnggotaAll).Methods("GET")

	router.HandleFunc("/api/deleteAllDataHasilUsaha", shuAnggota.DeleteAllDataHasilUsaha).Methods("DELETE")
	router.HandleFunc("/api/deleteAllDataSHU", shuAnggota.DeleteAllDataSHU).Methods("DELETE")
	router.HandleFunc("/api/deleteAllDataSimpanan", shuAnggota.DeleteAllDataSimpanan)
	router.HandleFunc("/api/GetSHUCadanganByUser",shuAnggota.GetSHUCadanganByUser).Methods("GET")

	// Serve static files and index
	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/index.html")
	})

	// serve semua file statis dari folder "templates"
	// misalnya: /style.css → templates/style.css
	router.PathPrefix("/").Handler(http.FileServer(http.Dir("templates/")))

	// ====== START SERVER ======
	log.Println("🚀 Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))

}

package config

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)


// DBUserManajemen adalah koneksi global ke database
var DBUserManajemen *sql.DB

// ConnectDB membuka koneksi ke database MySQL lokal (MAMP)
func ConnectDB() {
	var err error

	// Format: username:password@tcp(host:port)/nama_db
	dsn := "username:password@tcp(host:port)/nama_db"

	DBUserManajemen, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Gagal membuka koneksi DBUserManajemen: %v", err)
	}

	// Tes koneksi
	err = DBUserManajemen.Ping()
	if err != nil {
		log.Fatalf("Gagal konek ke DBUserManajemen: %v", err)
	}

	fmt.Println("✅ Berhasil konek ke database (DBUserManajemen)")
}

package main

import (
	"fmt"
	"strings"
	"time"
)

// --- KONSTANTA TARIF ---
const (
	TarifMotorAwal = 2000
	TarifMotorNext = 1000
	TarifMobilAwal = 5000
	TarifMobilNext = 3000
)

// --- STRUKTUR DATA ---
type Tiket struct {
	PlatNomor  string
	Jenis      string
	WaktuMasuk time.Time
}

// Global Variabel (Database Sementara)
var dataParkir = make(map[string]Tiket)

func main() {
	var pilihan string

	for {
		fmt.Println("\n=== PARKIR TELKOM UNIVERSITY SURABAYA ===")
		fmt.Println("1. Masuk")
		fmt.Println("2. Keluar")
		fmt.Println("3. Stop")
		fmt.Print("Pilih: ")

		// Menggunakan Scan biasa (pengganti bufio)
		fmt.Scan(&pilihan)

		switch pilihan {
		case "1":
			masuk()
		case "2":
			keluar()
		case "3":
			fmt.Println("Selesai.")
			return
		default:
			fmt.Println("Input salah.")
		}
	}
}

func masuk() {
	var plat, jenis string

	fmt.Print("Plat Nomor (Gunakan '-', contoh: B-1234-XY): ")
	fmt.Scan(&plat)
	plat = strings.ToUpper(plat)

	if _, ada := dataParkir[plat]; ada {
		fmt.Println("Gagal: Plat sudah ada!")
		return
	}

	fmt.Print("Jenis (motor/mobil): ")
	fmt.Scan(&jenis)
	jenis = strings.ToLower(jenis)

	if jenis != "motor" && jenis != "mobil" {
		fmt.Println("Jenis salah!")
		return
	}

	// Simpan data
	baru := Tiket{plat, jenis, time.Now()}
	dataParkir[plat] = baru

	fmt.Printf(">> Sukses Masuk: %s jam %s\n", plat, baru.WaktuMasuk.Format("15:04"))
}

func keluar() {
	var plat string
	var durasi int

	fmt.Print("Plat Nomor Keluar: ")
	fmt.Scan(&plat)
	plat = strings.ToUpper(plat)

	// Cek data
	tiket, ada := dataParkir[plat]
	if !ada {
		fmt.Println("Data tidak ditemukan!")
		return
	}

	fmt.Print("Durasi (jam): ")
	fmt.Scan(&durasi)

	if durasi < 1 {
		durasi = 1
	}

	// Hitung
	biaya := 0
	if tiket.Jenis == "motor" {
		biaya = TarifMotorAwal + ((durasi - 1) * TarifMotorNext)
	} else {
		biaya = TarifMobilAwal + ((durasi - 1) * TarifMobilNext)
	}

	// Struk
	fmt.Println("--- STRUK ---")
	fmt.Printf("Plat  : %s\n", tiket.PlatNomor)
	fmt.Printf("Biaya : Rp %d\n", biaya)
	fmt.Println("-------------")

	// Hapus data
	delete(dataParkir, plat)
}

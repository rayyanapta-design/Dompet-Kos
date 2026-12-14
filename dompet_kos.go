package main

import (
	"fmt"
	"strings"
)

const MAX_DATA = 100

type Transaksi struct {
	ID       int
	Tanggal  string
	Jenis    string
	Kategori string
	Nominal  int
}

type TabTransaksi [MAX_DATA]Transaksi

func main() {
	var data TabTransaksi
	var nData int = 0
	var totPemasukan int = 0
	var totPengeluaran int = 0
	var pilihan int

	for {
		saldo := totPemasukan - totPengeluaran
		tampilkanDashboard(saldo, totPemasukan)

		fmt.Println("1. Tambah Pemasukan")
		fmt.Println("2. Catat Pengeluaran")
		fmt.Println("3. Lihat Semua Riwayat Transaksi")
		fmt.Println("4. Cari Transaksi (by Kategori)")
		fmt.Println("5. Urutkan Pengeluaran (Termahal - Termurah)")
		fmt.Println("6. Rekap Total per Kategori")
		fmt.Println("0. Keluar")
		fmt.Println("========================================")
		fmt.Print("Pilih menu (0-6): ")

		_, err := fmt.Scanln(&pilihan)
		if err != nil {
			var discard string
			fmt.Scanln(&discard)
			fmt.Println("\n[ERROR] Pilihan menu harus berupa angka 0-6!")
			continue
		}

		if pilihan == 0 {
			fmt.Println("\nTerima kasih telah menggunakan Dompet Kos. Tetap hemat!")
			break
		}

		switch pilihan {
		case 1:
			tambahPemasukan(&data, &nData, &totPemasukan)
		case 2:
			catatPengeluaran(&data, &nData, &totPengeluaran, saldo)
		case 3:
			lihatRiwayat(data, nData)
		case 4:
			cariTransaksi(data, nData)
		case 5:
			urutkanPengeluaran(data, nData)
		case 6:
			rekapKategori(data, nData, totPengeluaran)
		default:
			fmt.Println("\n[ERROR] Pilihan menu tidak valid!")
		}
	}
}

func tampilkanDashboard(saldo, pemasukan int) {
	batasAman := 0.2 * float64(pemasukan)
	fmt.Println("\n========================================")
	fmt.Println("   DOMPET KOS - PENCATAT KEUANGAN MABA  ")
	fmt.Println("========================================")
	fmt.Printf("Saldo Saat Ini : Rp %d\n", saldo)

	if pemasukan > 0 && float64(saldo) < batasAman {
		fmt.Println("Status         : [WASPADA] Saldo di bawah 20%! Mode hemat.")
	} else {
		fmt.Println("Status         : AMAN")
	}
	fmt.Println("----------------------------------------")
}

func tambahPemasukan(data *TabTransaksi, n *int, totMasuk *int) {
	if *n >= MAX_DATA {
		fmt.Println("\n[ERROR] Kapasitas penyimpanan penuh!")
		return
	}

	var tgl, kat string
	var nom int

	fmt.Print("Masukkan Tanggal (contoh: 16-11-2026): ")
	fmt.Scanln(&tgl)
	fmt.Print("Sumber Pemasukan (contoh: Kiriman/Gaji): ")
	fmt.Scanln(&kat)
	fmt.Print("Nominal Pemasukan (Rp): ")
	_, err := fmt.Scanln(&nom)

	if err != nil || nom <= 0 {
		var discard string
		fmt.Scanln(&discard)
		fmt.Println("\n[ERROR] Nominal harus berupa angka positif lebih dari 0!")
		return
	}

	if strings.TrimSpace(tgl) == "" || strings.TrimSpace(kat) == "" {
		fmt.Println("\n[ERROR] Tanggal dan sumber pemasukan tidak boleh kosong!")
		return
	}

	data[*n] = Transaksi{
		ID:       *n + 1,
		Tanggal:  tgl,
		Jenis:    "Pemasukan",
		Kategori: kat,
		Nominal:  nom,
	}
	*n++
	*totMasuk += nom
	fmt.Println("\n[SUKSES] Pemasukan berhasil dicatat!")
}

func catatPengeluaran(data *TabTransaksi, n *int, totKeluar *int, saldo int) {
	if *n >= MAX_DATA {
		fmt.Println("\n[ERROR] Kapasitas penyimpanan penuh!")
		return
	}

	var pilihKat, nom int
	var tgl, kat string

	fmt.Println("\nPilih Kategori Pengeluaran:")
	fmt.Println("1. Makan")
	fmt.Println("2. Kopi/Jajan")
	fmt.Println("3. Kos/Listrik")
	fmt.Println("4. Kuota")
	fmt.Println("5. Lainnya")
	fmt.Print("Pilih (1-5): ")
	fmt.Scanln(&pilihKat)

	switch pilihKat {
	case 1:
		kat = "Makan"
	case 2:
		kat = "Kopi/Jajan"
	case 3:
		kat = "Kos/Listrik"
	case 4:
		kat = "Kuota"
	case 5:
		kat = "Lainnya"
	default:
		fmt.Println("\n[ERROR] Kategori tidak valid!")
		return
	}

	fmt.Print("Masukkan Tanggal (contoh: 16-11-2026): ")
	fmt.Scanln(&tgl)
	fmt.Print("Nominal Pengeluaran (Rp): ")
	_, err := fmt.Scanln(&nom)

	if err != nil || nom <= 0 {
		var discard string
		fmt.Scanln(&discard)
		fmt.Println("\n[ERROR] Nominal harus lebih dari 0!")
		return
	}

	if nom > saldo {
		fmt.Printf("\n[ERROR] Saldo tidak mencukupi! Sisa saldo Anda: Rp %d\n", saldo)
		return
	}

	data[*n] = Transaksi{
		ID:       *n + 1,
		Tanggal:  tgl,
		Jenis:    "Pengeluaran",
		Kategori: kat,
		Nominal:  nom,
	}
	*n++
	*totKeluar += nom
	fmt.Println("\n[SUKSES] Pengeluaran berhasil dicatat!")
}

func lihatRiwayat(data TabTransaksi, n int) {
	if n == 0 {
		fmt.Println("\n[INFO] Belum ada data transaksi yang tersimpan.")
		return
	}

	fmt.Println("\n--- RIWAYAT SEMUA TRANSAKSI ---")
	fmt.Printf("%-4s | %-12s | %-12s | %-14s | %s\n", "ID", "Tanggal", "Jenis", "Kategori", "Nominal")
	fmt.Println("-----------------------------------------------------------------")
	for i := 0; i < n; i++ {
		fmt.Printf("%-4d | %-12s | %-12s | %-14s | Rp %d\n",
			data[i].ID, data[i].Tanggal, data[i].Jenis, data[i].Kategori, data[i].Nominal)
	}
}

func cariTransaksi(data TabTransaksi, n int) {
	if n == 0 {
		fmt.Println("\n[INFO] Belum ada data transaksi yang tersimpan.")
		return
	}

	var keyword string
	fmt.Print("\nMasukkan Kategori yang dicari (contoh: Makan): ")
	fmt.Scanln(&keyword)

	ditemukan := false
	fmt.Printf("\n--- HASIL PENCARIAN KATEGORI: %s ---\n", keyword)
	for i := 0; i < n; i++ {
		// Sequential Search (case-insensitive)
		if strings.EqualFold(data[i].Kategori, keyword) {
			fmt.Printf("[%s] %s - %s : Rp %d\n",
				data[i].Tanggal, data[i].Jenis, data[i].Kategori, data[i].Nominal)
			ditemukan = true
		}
	}

	if !ditemukan {
		fmt.Println("[INFO] Tidak ditemukan transaksi dengan kategori tersebut.")
	}
}

func urutkanPengeluaran(data TabTransaksi, n int) {
	if n == 0 {
		fmt.Println("\n[INFO] Belum ada data transaksi yang tersimpan.")
		return
	}

	// Salin ke array sementara agar data asli tidak berubah urutannya
	temp := data

	// Selection Sort Descending (Nominal Terbesar ke Terkecil)
	for i := 0; i < n-1; i++ {
		idxMax := i
		for j := i + 1; j < n; j++ {
			if temp[j].Nominal > temp[idxMax].Nominal {
				idxMax = j
			}
		}
		temp[i], temp[idxMax] = temp[idxMax], temp[i]
	}

	fmt.Println("\n--- PENGELUARAN TERBESAR KE TERKECIL ---")
	adaPengeluaran := false
	for i := 0; i < n; i++ {
		if temp[i].Jenis == "Pengeluaran" {
			fmt.Printf("Rp %-10d | %-14s | %s\n",
				temp[i].Nominal, temp[i].Kategori, temp[i].Tanggal)
			adaPengeluaran = true
		}
	}

	if !adaPengeluaran {
		fmt.Println("[INFO] Belum ada catatan pengeluaran.")
	}
}

func rekapKategori(data TabTransaksi, n int, totKeluar int) {
	if n == 0 || totKeluar == 0 {
		fmt.Println("\n[INFO] Belum ada data pengeluaran untuk direkap.")
		return
	}

	kategoriList := [5]string{"Makan", "Kopi/Jajan", "Kos/Listrik", "Kuota", "Lainnya"}

	fmt.Println("\n--- REKAP PENGELUARAN PER KATEGORI ---")
	for k := 0; k < len(kategoriList); k++ {
		subtotal := 0
		for i := 0; i < n; i++ {
			if data[i].Jenis == "Pengeluaran" && data[i].Kategori == kategoriList[k] {
				subtotal += data[i].Nominal
			}
		}
		persen := (float64(subtotal) / float64(totKeluar)) * 100
		fmt.Printf("%-14s : Rp %-10d (%.1f%%)\n", kategoriList[k], subtotal, persen)
	}
	fmt.Println("----------------------------------------")
	fmt.Printf("Total Keluar   : Rp %d\n", totKeluar)
}

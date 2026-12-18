package main

import "fmt"

func main() {
	// Deklarasi variabel menggunakan semua tipe data dasar
	var namaKasir, namaBarang, ulangTransaksi, statusMember string
	var pilihanMenu, jumlahBeli, totalItem int
	var hargaSatuan, subtotal, totalBelanja, diskon, totalAkhir, uangBayar, kembalian float64
	var isMember, lanjutBelanja, transaksiAktif bool

	fmt.Println("==========================================")
	fmt.Println("   SISTEM KASIR MINIMARKET SEDERHANA")
	fmt.Println("==========================================")
	fmt.Print("Masukkan Nama Kasir: ")
	fmt.Scan(&namaKasir)

	transaksiAktif = true

	// Perulangan utama untuk melayani banyak pelanggan
	for transaksiAktif {
		// Reset nilai untuk pelanggan baru
		totalBelanja = 0
		totalItem = 0
		lanjutBelanja = true

		fmt.Println("\n--- TRANSAKSI BARU ---")

		// Perulangan untuk menginput banyak barang dalam 1 keranjang
		for lanjutBelanja {
			fmt.Println("\nMenu Input Barang:")
			fmt.Println("1. Tambah Barang ke Keranjang")
			fmt.Println("2. Selesai & Hitung Pembayaran")
			fmt.Print("Pilih menu (1/2): ")
			fmt.Scan(&pilihanMenu)

			switch pilihanMenu {
			case 1:
				fmt.Print("Nama Barang (1 kata, cth: Kopi/Roti): ")
				fmt.Scan(&namaBarang)

				// Validasi harga tidak boleh <= 0
				fmt.Print("Harga Satuan (Rp): ")
				fmt.Scan(&hargaSatuan)
				for hargaSatuan <= 0 {
					fmt.Println("Error: Harga harus lebih dari 0!")
					fmt.Print("Masukkan ulang Harga Satuan (Rp): ")
					fmt.Scan(&hargaSatuan)
				}

				// Validasi jumlah beli tidak boleh <= 0
				fmt.Print("Jumlah Beli: ")
				fmt.Scan(&jumlahBeli)
				for jumlahBeli <= 0 {
					fmt.Println("Error: Jumlah beli minimal 1!")
					fmt.Print("Masukkan ulang Jumlah Beli: ")
					fmt.Scan(&jumlahBeli)
				}

				// Konversi tipe data int ke float64 untuk perkalian
				subtotal = hargaSatuan * float64(jumlahBeli)
				totalBelanja = totalBelanja + subtotal
				totalItem = totalItem + jumlahBeli

				fmt.Printf("-> Berhasil ditambahkan: %s (%d x Rp%.2f) = Rp%.2f\n", namaBarang, jumlahBeli, hargaSatuan, subtotal)

			case 2:
				if totalItem == 0 {
					fmt.Println("Peringatan: Keranjang masih kosong! Masukkan minimal 1 barang.")
				} else {
					lanjutBelanja = false
				}

			default:
				// Error handling jika input menu selain 1 atau 2
				fmt.Println("Error: Pilihan menu tidak valid! Masukkan 1 atau 2.")
			}
		}

		// Pengecekan Status Member (Tipe data Boolean)
		fmt.Print("\nApakah pelanggan memiliki kartu member? (y/n): ")
		fmt.Scan(&statusMember)
		if statusMember == "y" || statusMember == "Y" {
			isMember = true
		} else {
			isMember = false
		}

		// Logika Percabangan Diskon Bertingkat
		// Aturan: Belanja >= 100.000 diskon 10%, >= 50.000 diskon 5%, tambah 5% jika member
		diskon = 0
		if totalBelanja >= 100000 {
			diskon = totalBelanja * 0.10
		} else if totalBelanja >= 50000 {
			diskon = totalBelanja * 0.05
		}

		if isMember {
			diskon = diskon + (totalBelanja * 0.05)
		}

		totalAkhir = totalBelanja - diskon

		// Tampilkan Rincian Tagihan
		fmt.Println("\n------------------------------------------")
		fmt.Printf("Total Item    : %d barang\n", totalItem)
		fmt.Printf("Total Belanja : Rp%.2f\n", totalBelanja)
		fmt.Printf("Total Diskon  : Rp%.2f\n", diskon)
		fmt.Printf("Total Bayar   : Rp%.2f\n", totalAkhir)
		fmt.Println("------------------------------------------")

		// Input Pembayaran & Validasi Uang Kurang
		fmt.Print("Masukkan Uang Tunai Pelanggan (Rp): ")
		fmt.Scan(&uangBayar)
		for uangBayar < totalAkhir {
			fmt.Printf("Error: Uang kurang Rp%.2f! Minta tambahan pembayaran.\n", totalAkhir-uangBayar)
			fmt.Print("Masukkan Uang Tunai Pelanggan (Rp): ")
			fmt.Scan(&uangBayar)
		}

		kembalian = uangBayar - totalAkhir

		// Cetak Struk Akhir
		fmt.Println("\n==========================================")
		fmt.Println("             STRUK PEMBAYARAN")
		fmt.Println("==========================================")
		fmt.Printf("Kasir         : %s\n", namaKasir)
		fmt.Printf("Status Member : %t\n", isMember)
		fmt.Printf("Total Belanja : Rp%.2f\n", totalBelanja)
		fmt.Printf("Potongan      : Rp%.2f\n", diskon)
		fmt.Printf("Total Akhir   : Rp%.2f\n", totalAkhir)
		fmt.Printf("Tunai         : Rp%.2f\n", uangBayar)
		fmt.Printf("Kembalian     : Rp%.2f\n", kembalian)
		fmt.Println("==========================================")

		// Tanya apakah ingin melayani pelanggan berikutnya
		fmt.Print("\nLayani pelanggan berikutnya? (y/n): ")
		fmt.Scan(&ulangTransaksi)
		if ulangTransaksi != "y" && ulangTransaksi != "Y" {
			transaksiAktif = false
		}
	}

	fmt.Println("\nProgram Kasir Selesai. Terima kasih,", namaKasir)
}
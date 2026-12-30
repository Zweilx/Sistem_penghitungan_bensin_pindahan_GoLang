package main

import "fmt"

func main() {
	// ================= KAMUS =================
	var ulangSimulasi, tambahBarang, isFragile bool
	var jawabFragile, jawabTambah, jawabUlang string
	var pilihKendaraan, pilihKategori int
	var namaKendaraan, faktor string
	var maxBerat, maxVol, konsumsiBBM float64
	var jarak, beratBarang, volBarang, volEfektif float64
	var totalBarang int
	var totalBerat, totalVol float64
	var tripBerat, tripVol, totalTrip, trip int
	var totalJarak, bensinPergi, bensinPulang, bensinTrip, totalBensin float64

	// ================= ALGORITMA =================
	ulangSimulasi = true

	for ulangSimulasi == true {
		fmt.Println("\n========================================================")
		fmt.Println("          KOSMOVE CLI - ESTIMATOR BENSIN PINDAHAN       ")
		fmt.Println("========================================================")
		fmt.Println("Pilihan Kendaraan:")
		fmt.Println("  [1] Mobil MPV    (Maks 250 kg | 600 L  | 12.0 km/L)")
		fmt.Println("  [2] Mobil Pickup (Maks 800 kg | 2000 L |  9.0 km/L)")
		fmt.Println("--------------------------------------------------------")

		pilihKendaraan = 0
		for pilihKendaraan != 1 && pilihKendaraan != 2 {
			fmt.Print("Pilih kendaraan (1: Mobil MPV, 2: Mobil Pickup) : ")
			fmt.Scan(&pilihKendaraan)
			if pilihKendaraan != 1 && pilihKendaraan != 2 {
				fmt.Println("  [!] Error: Pilihan harus 1 atau 2")
			}
		}

		if pilihKendaraan == 1 {
			namaKendaraan = "Mobil_MPV"
			maxBerat = 250.0
			maxVol = 600.0
			konsumsiBBM = 12.0
		} else {
			namaKendaraan = "Mobil_Pickup"
			maxBerat = 800.0
			maxVol = 2000.0
			konsumsiBBM = 9.0
		}

		jarak = 0.0
		for jarak <= 0.0 {
			fmt.Print("Masukkan jarak kos lama ke baru (km)            : ")
			fmt.Scan(&jarak)
			if jarak <= 0.0 {
				fmt.Println("  [!] Error: Jarak harus > 0")
			}
		}

		totalBarang = 0
		totalBerat = 0.0
		totalVol = 0.0
		tambahBarang = true

		fmt.Println("\n--------------------------------------------------------")
		fmt.Println("                   INPUT DAFTAR BARANG                  ")
		fmt.Println("--------------------------------------------------------")

		for tambahBarang == true {
			fmt.Printf("\n--- Barang ke-%d ---\n", totalBarang+1)
			fmt.Println("Kategori: [1] Kardus | [2] Koper | [3] Elektronik | [4] Perabot | [5] Galon")

			pilihKategori = 0
			for pilihKategori < 1 || pilihKategori > 5 {
				fmt.Print("Masukkan kategori (1-5)                         : ")
				fmt.Scan(&pilihKategori)
				if pilihKategori < 1 || pilihKategori > 5 {
					fmt.Println("  [!] Error: Kategori harus 1-5")
				}
			}

			if pilihKategori == 3 {
				isFragile = true
			} else {
				jawabFragile = ""
				for jawabFragile != "y" && jawabFragile != "n" {
					fmt.Print("Apakah barang fragile? (y/n)                    : ")
					fmt.Scan(&jawabFragile)
					if jawabFragile != "y" && jawabFragile != "n" {
						fmt.Println("  [!] Error: Input harus y atau n")
					}
				}

				if jawabFragile == "y" {
					isFragile = true
				} else {
					isFragile = false
				}
			}

			beratBarang = 0.0
			volBarang = 0.0
			for beratBarang <= 0.0 || volBarang <= 0.0 {
				fmt.Print("Masukkan berat barang (kg)                      : ")
				fmt.Scan(&beratBarang)
				fmt.Print("Masukkan volume barang (L)                      : ")
				fmt.Scan(&volBarang)
				if beratBarang <= 0.0 || volBarang <= 0.0 {
					fmt.Println("  [!] Error: Berat & Volume harus > 0")
				}
			}

			if isFragile == true {
				volEfektif = volBarang * 1.2
			} else {
				volEfektif = volBarang
			}

			if beratBarang > maxBerat || volEfektif > maxVol {
				fmt.Println("  [!] Error: Barang melebihi kapasitas 1 kali angkut")
			} else {
				totalBarang = totalBarang + 1
				totalBerat = totalBerat + beratBarang
				totalVol = totalVol + volEfektif
				fmt.Printf("  [OK] Barang masuk daftar. Total sementara: %.1f kg | %.1f L\n", totalBerat, totalVol)
			}

			jawabTambah = ""
			for jawabTambah != "y" && jawabTambah != "n" {
				fmt.Print("Tambah barang lain? (y/n)                       : ")
				fmt.Scan(&jawabTambah)
				if jawabTambah != "y" && jawabTambah != "n" {
					fmt.Println("  [!] Error: Input harus y atau n")
				}
			}

			if jawabTambah == "y" {
				tambahBarang = true
			} else {
				tambahBarang = false
			}
		}

		if totalBarang == 0 {
			fmt.Println("\n--------------------------------------------------------")
			fmt.Println("  Tidak ada barang yang didata")
			fmt.Println("--------------------------------------------------------")
		} else {
			tripBerat = int(totalBerat / maxBerat)
			if totalBerat > float64(tripBerat)*maxBerat {
				tripBerat = tripBerat + 1
			}

			tripVol = int(totalVol / maxVol)
			if totalVol > float64(tripVol)*maxVol {
				tripVol = tripVol + 1
			}

			if tripBerat >= tripVol {
				totalTrip = tripBerat
				faktor = "Berat"
			} else {
				totalTrip = tripVol
				faktor = "Volume"
			}

			totalJarak = float64(2*totalTrip-1) * jarak
			totalBensin = 0.0

			fmt.Println("\n--------------------------------------------------------")
			fmt.Println("                RINCIAN BENSIN PER TRIP                 ")
			fmt.Println("--------------------------------------------------------")

			for trip = 1; trip <= totalTrip; trip++ {
				bensinPergi = (jarak / konsumsiBBM) * 1.15
				if trip < totalTrip {
					bensinPulang = jarak / konsumsiBBM
				} else {
					bensinPulang = 0.0
				}
				bensinTrip = bensinPergi + bensinPulang
				totalBensin = totalBensin + bensinTrip
				fmt.Printf("  Trip ke-%-2d : %.2f L\n", trip, bensinTrip)
			}

			fmt.Println("\n========================================================")
			fmt.Println("                 LAPORAN AKHIR KOSMOVE                  ")
			fmt.Println("========================================================")
			fmt.Printf("  Kendaraan              : %s\n", namaKendaraan)
			fmt.Printf("  Total Barang           : %d (%.1f kg | %.1f L)\n", totalBarang, totalBerat, totalVol)
			fmt.Printf("  Total Trip             : %d (Faktor: %s)\n", totalTrip, faktor)
			fmt.Printf("  Total Jarak OTR        : %.1f km\n", totalJarak)
			fmt.Printf("  Perkiraan Total Bensin : %.2f L\n", totalBensin)
			fmt.Println("========================================================")
		}

		jawabUlang = ""
		for jawabUlang != "y" && jawabUlang != "n" {
			fmt.Print("\nHitung ulang simulasi lain? (y/n)               : ")
			fmt.Scan(&jawabUlang)
			if jawabUlang != "y" && jawabUlang != "n" {
				fmt.Println("  [!] Error: Input harus y atau n")
			}
		}

		if jawabUlang == "y" {
			ulangSimulasi = true
		} else {
			ulangSimulasi = false
		}
	}

	fmt.Println("\n========================================================")
	fmt.Println("                        Selesai.                        ")
	fmt.Println("========================================================")
}

package main

import "fmt"

func main() {

	var nama, nasal, ntujuan, nkelas, nperiode string
	var usia, asal, tujuan, Kelas, periode int
	var harga float64
	var inputvalidasal, inputvalidtujuan, inputvalidkelas, inputvalidperiode, inputvalidusia bool




	inputvalidusia = false
	for !inputvalidusia {
		fmt.Println("====================================================")
		fmt.Println("   TIKU - APLIKASI TIKET KERETA      ")
		fmt.Println("====================================================")
		fmt.Print("Silahkan masukkan nama anda : ")
		fmt.Scan(&nama)
		fmt.Print("Usia : ")
		fmt.Scan(&usia)
		if usia < 1 || usia > 140 {
			fmt.Println("====================================================")
			fmt.Println("[ERROR] Usia tidak valid.")
		} else {
			inputvalidusia = true
		}
	}



	inputvalidasal = false
	for !inputvalidasal {
		fmt.Println("====================================================")
		fmt.Println("1. Jakarta")
		fmt.Println("2. Bandung")
		fmt.Println("3. Yogyakarta")
		fmt.Println("4. Surabaya")
		fmt.Print("Pilih Stasiun Asal (1-4): ")
		fmt.Scan(&asal)
		if asal < 1 || asal > 4 {
			fmt.Println("====================================================")
			fmt.Println("[ERROR] Stasiun tidak ada di dalam list.")
		} else {
			inputvalidasal = true
		}
	}

	inputvalidtujuan = false
	for !inputvalidtujuan {
		fmt.Println("====================================================")
		fmt.Println("1. Jakarta")
		fmt.Println("2. Bandung")
		fmt.Println("3. Yogyakarta")
		fmt.Println("4. Surabaya")
		fmt.Print("Pilih Stasiun Tujuan (1-4): ")
		fmt.Scan(&tujuan)
		if tujuan == asal {
			fmt.Println("====================================================")
			fmt.Println("[ERROR] Stasiun asal dan tujuan tidak boleh sama.")
		} else if tujuan < 1 || tujuan > 4 {
			fmt.Println("====================================================")
			fmt.Println("[ERROR] Stasiun tidak ada di dalam list.")
		} else {
			inputvalidtujuan = true
		}
	}

	if asal == 1 {
		nasal = "Jakarta"
		if tujuan == 2 {
			ntujuan = "Bandung"
			harga = 100
		} else if tujuan == 3 {
			ntujuan = "Yogyakarta"
			harga = 250
		} else if tujuan == 4 {
			ntujuan = "Surabaya"
			harga = 350
		}
	} else if asal == 2 {
		nasal = "Bandung"
		if tujuan == 1 {
			ntujuan = "Jakarta"
			harga = 100
		} else if tujuan == 3 {
			ntujuan = "Yogyakarta"
			harga = 150
		} else if tujuan == 4 {
			ntujuan = "Surabaya"
			harga = 250
		}
	} else if asal == 3 {
		nasal = "Yogyakarta"
		if tujuan == 1 {
			ntujuan = "Jakarta"
			harga = 200
		} else if tujuan == 2 {
			ntujuan = "Bandung"
			harga = 150
		} else if tujuan == 4 {
			ntujuan = "Surabaya"
			harga = 200
		}
	} else {
		nasal = "Surabaya"
		if tujuan == 1 {
			ntujuan = "Jakarta"
			harga = 350
		} else if tujuan == 2 {
			ntujuan = "Bandung"
			harga = 250
		} else if tujuan == 3 {
			ntujuan = "Yogyakarta"
			harga = 100
		}
	}

	inputvalidkelas = false
	for !inputvalidkelas {
		fmt.Println("====================================================")
		fmt.Println("1. Ekonomi")
		fmt.Println("2. Bisnis")
		fmt.Println("3. Eksekutif")
		fmt.Print("Pilih Kelas Gerbong (1-3): ")
		fmt.Scan(&Kelas)
		if Kelas < 1 || Kelas > 3 {
			fmt.Println("====================================================")
			fmt.Println("[ERROR] Kelas gerbong tidak ada di dalam list.")
		} else {
			inputvalidkelas = true
		}
	}


	if Kelas == 1 {
		nkelas = "Ekonomi"
		harga = harga
	} else if Kelas == 2 {
		nkelas = "Bisnis"
		harga = harga * 1.5
	} else {
		nkelas = "Eksekutif"
		harga = harga * 2.5
	}


	inputvalidperiode = false
	for !inputvalidperiode {
		fmt.Println("====================================================")
		fmt.Println("1. Weekday")
		fmt.Println("2. Weekend / Liburan")
		fmt.Print("Pilih periode keberangkatan (1-2): ")
		fmt.Scan(&periode)
		if periode < 1 || periode > 2 {
			fmt.Println("====================================================")
			fmt.Println("[ERROR] Periode keberangkatan tidak ada di dalam list.")
		} else {
			inputvalidperiode = true
		}
	}


	if periode == 1 {
		nperiode = "Weekday"
		harga = harga * 1
	} else {
		nperiode = "Weekend / Liburan"
		harga = harga * 1.2
	}



	if usia < 3 {
		harga = harga * 0
	} else if usia >= 3 && usia <= 10 {
		harga = harga * 0.9
	} else {
		harga = harga * 1
	}



	fmt.Println("====================================================")
	fmt.Println("")
	fmt.Println("")
	fmt.Println("")
	fmt.Println("====================================================")
	fmt.Println("                       TIKET                        ")
	fmt.Println("====================================================")
	fmt.Println("Nama : ", nama)
	fmt.Println("Usia : ", usia)
	fmt.Println("Stasiun Asal : ", nasal)
	fmt.Println("Stasiun Tujuan : ", ntujuan)
	fmt.Println("Kelas Gerbong : ", nkelas)
	fmt.Println("Periode keberangkatan : ", nperiode)
	fmt.Print("Total pembayaran : Rp ", harga, ".000,00\n")
	fmt.Println("====================================================")
	fmt.Println("====================================================")

}

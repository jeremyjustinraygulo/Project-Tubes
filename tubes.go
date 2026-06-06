package main

import "fmt"

const MAX int = 100

type Buku struct {
	judul      string
	pengarang  string
	tahunTerbit int
	isbn       string
}

type KoleksiBuku struct {
	data [MAX]Buku
	n    int
}

func inputBuku(koleksi *KoleksiBuku) {
	// I.S. koleksi mungkin sudah berisi buku sebelumnya
	// F.S. satu buku baru ditambahkan ke koleksi
	if koleksi.n >= MAX {
		fmt.Println("Koleksi sudah penuh!")
		return
	}

	var judul string
	var pengarang string
	var tahun int
	var isbn string

	fmt.Print("Masukkan Judul     : ")
	fmt.Scan(&judul)
	fmt.Print("Masukkan Pengarang : ")
	fmt.Scan(&pengarang)
	fmt.Print("Masukkan Tahun Terbit : ")
	fmt.Scan(&tahun)
	fmt.Print("Masukkan ISBN      : ")
	fmt.Scan(&isbn)

	koleksi.data[koleksi.n].judul = judul
	koleksi.data[koleksi.n].pengarang = pengarang
	koleksi.data[koleksi.n].tahunTerbit = tahun
	koleksi.data[koleksi.n].isbn = isbn
	koleksi.n = koleksi.n + 1

	fmt.Println("Buku berhasil ditambahkan!")
}

func tampilkanBuku(koleksi KoleksiBuku) {
	// I.S. koleksi berisi n buku
	// F.S. semua buku ditampilkan ke layar
	if koleksi.n == 0 {
		fmt.Println("Koleksi kosong.")
		return
	}

	fmt.Println("============================================================")
	fmt.Println("               DAFTAR BUKU PERPUSTAKAAN                    ")
	fmt.Println("============================================================")

	var i int
	i = 0
	for i < koleksi.n {
		fmt.Println("------------------------------------------------------------")
		fmt.Println("No          :", i+1)
		fmt.Println("Judul       :", koleksi.data[i].judul)
		fmt.Println("Pengarang   :", koleksi.data[i].pengarang)
		fmt.Println("Tahun Terbit:", koleksi.data[i].tahunTerbit)
		fmt.Println("ISBN        :", koleksi.data[i].isbn)
		i = i + 1
	}
	fmt.Println("============================================================")
}


func sortAscending(koleksi *KoleksiBuku) {
	// I.S. koleksi berisi n buku dalam urutan sembarang
	// F.S. koleksi terurut berdasarkan tahun terbit dari terlama ke terbaru
	var i int
	var j int
	var idxMin int
	var temp Buku

	i = 0
	for i < koleksi.n-1 {
		idxMin = i
		j = i + 1
		for j < koleksi.n {
			if koleksi.data[j].tahunTerbit < koleksi.data[idxMin].tahunTerbit {
				idxMin = j
			}
			j = j + 1
		}
		if idxMin != i {
			temp = koleksi.data[i]
			koleksi.data[i] = koleksi.data[idxMin]
			koleksi.data[idxMin] = temp
		}
		i = i + 1
	}
	fmt.Println("Buku berhasil diurutkan dari terlama ke terbaru!")
}


func sortDescending(koleksi *KoleksiBuku) {
	// I.S. koleksi berisi n buku dalam urutan sembarang
	// F.S. koleksi terurut berdasarkan tahun terbit dari terbaru ke terlama
	var i int
	var j int
	var idxMax int
	var temp Buku

	i = 0
	for i < koleksi.n-1 {
		idxMax = i
		j = i + 1
		for j < koleksi.n {
			if koleksi.data[j].tahunTerbit > koleksi.data[idxMax].tahunTerbit {
				idxMax = j
			}
			j = j + 1
		}
		if idxMax != i {
			temp = koleksi.data[i]
			koleksi.data[i] = koleksi.data[idxMax]
			koleksi.data[idxMax] = temp
		}
		i = i + 1
	}
	fmt.Println("Buku berhasil diurutkan dari terbaru ke terlama!")
}



func binarySearch(koleksi KoleksiBuku, judul string) int {
	// I.S. koleksi terurut ascending berdasarkan judul
	// F.S. mengembalikan indeks buku jika ditemukan, -1 jika tidak

	// Sort berdasarkan judul dulu (selection sort string)
	var tempKoleksi KoleksiBuku
	tempKoleksi = koleksi

	var a int
	var b int
	var idxMin int
	var temp Buku

	a = 0
	for a < tempKoleksi.n-1 {
		idxMin = a
		b = a + 1
		for b < tempKoleksi.n {
			if tempKoleksi.data[b].judul < tempKoleksi.data[idxMin].judul {
				idxMin = b
			}
			b = b + 1
		}
		if idxMin != a {
			temp = tempKoleksi.data[a]
			tempKoleksi.data[a] = tempKoleksi.data[idxMin]
			tempKoleksi.data[idxMin] = temp
		}
		a = a + 1
	}

	var low int
	var high int
	var mid int

	low = 0
	high = tempKoleksi.n - 1

	for low <= high {
		mid = (low + high) / 2
		if tempKoleksi.data[mid].judul == judul {
			return mid
		} else if tempKoleksi.data[mid].judul < judul {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return -1
}


func tampilkanHasil(koleksi KoleksiBuku, idx int) {
	// I.S. idx adalah indeks hasil pencarian
	// F.S. menampilkan data buku jika ditemukan
	if idx == -1 {
		fmt.Println("Buku tidak ditemukan.")
	} else {
		fmt.Println("============================================================")
		fmt.Println("Buku ditemukan!")
		fmt.Println("Judul       :", koleksi.data[idx].judul)
		fmt.Println("Pengarang   :", koleksi.data[idx].pengarang)
		fmt.Println("Tahun Terbit:", koleksi.data[idx].tahunTerbit)
		fmt.Println("ISBN        :", koleksi.data[idx].isbn)
		fmt.Println("============================================================")
	}
}

func hitungBuku(koleksi KoleksiBuku, i int) int {
	// I.S. i adalah indeks awal penghitungan
	// F.S. mengembalikan jumlah buku dalam koleksi secara rekursif
	if i >= koleksi.n {
		return 0
	}
	return 1 + hitungBuku(koleksi, i+1)
}

func menuCari(koleksi KoleksiBuku) {
	// I.S. koleksi berisi n buku
	// F.S. pencarian dilakukan menggunakan binary search
	var judul string
	var idx int

	fmt.Println("\n--- MENU PENCARIAN ---")
	fmt.Print("Masukkan judul yang dicari: ")
	fmt.Scan(&judul)

	idx = binarySearch(koleksi, judul)
	if idx == -1 {
		fmt.Println("Buku tidak ditemukan.")
	} else {
		fmt.Println("============================================================")
		fmt.Println("Buku ditemukan! (hasil binary search)")
		fmt.Println("Judul       :", judul)
		fmt.Println("============================================================")
	}
}


func menuSort(koleksi *KoleksiBuku) {
	// I.S. koleksi berisi n buku
	// F.S. koleksi terurut sesuai pilihan pengguna
	var pilih int

	fmt.Println("\n--- MENU SORTING ---")
	fmt.Println("1. Urutkan Ascending (terlama ke terbaru)")
	fmt.Println("2. Urutkan Descending (terbaru ke terlama)")
	fmt.Print("Pilih urutan: ")
	fmt.Scan(&pilih)

	if pilih == 1 {
		sortAscending(koleksi)
	} else if pilih == 2 {
		sortDescending(koleksi)
	} else {
		fmt.Println("Pilihan tidak valid.")
	}
}


func main() {
	var koleksi KoleksiBuku
	koleksi.n = 0

	var pilih int
	var lanjut bool
	lanjut = true

	fmt.Println("============================================================")
	fmt.Println("        APLIKASI PENGELOLAAN BUKU PERPUSTAKAAN              ")
	fmt.Println("============================================================")

	for lanjut {
		fmt.Println("\n===== MENU UTAMA =====")
		fmt.Println("1. Tambah Buku")
		fmt.Println("2. Tampilkan Semua Buku")
		fmt.Println("3. Cari Buku")
		fmt.Println("4. Urutkan Buku")
		fmt.Println("5. Hitung Total Buku")
		fmt.Println("6. Keluar")
		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilih)

		if pilih == 1 {
			inputBuku(&koleksi)
		} else if pilih == 2 {
			tampilkanBuku(koleksi)
		} else if pilih == 3 {
			if koleksi.n == 0 {
				fmt.Println("Koleksi masih kosong, tambahkan buku terlebih dahulu.")
			} else {
				menuCari(koleksi)
			}
		} else if pilih == 4 {
			if koleksi.n == 0 {
				fmt.Println("Koleksi masih kosong, tambahkan buku terlebih dahulu.")
			} else {
				menuSort(&koleksi)
				tampilkanBuku(koleksi)
			}
		} else if pilih == 5 {
			var total int
			total = hitungBuku(koleksi, 0)
			fmt.Println("Total buku dalam koleksi:", total)
		} else if pilih == 6 {
			fmt.Println("Terima kasih! Program selesai.")
			lanjut = false
		} else {
			fmt.Println("Pilihan tidak valid, coba lagi.")
		}
	}
}
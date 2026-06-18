package main

import "fmt"

const MAX int = 100

type Buku struct {
	judul       string
	pengarang   string
	kategori    string
	tahunTerbit int
	isbn        string
	status      string
}

type KoleksiBuku struct {
	data [MAX]Buku
	n    int
}

func isiDataDummy(koleksi *KoleksiBuku) {
	// I.S. terdefinisi sebuah koleksi buku
	// F.S. koleksi berisi 10 data buku dummy yang siap digunakan untuk pengujian program
	koleksi.data[0] = Buku{"LaskarPelangi", "AndreaHirata", "Novel", 2005, "ISBN001", "Tersedia"}
	koleksi.data[1] = Buku{"Bumi", "TereLiye", "Fantasi", 2014, "ISBN002", "Dipinjam"}
	koleksi.data[2] = Buku{"Negeri5Menara", "AhmadFuadi", "Novel", 2009, "ISBN003", "Tersedia"}
	koleksi.data[3] = Buku{"Dilan1990", "PidiBaiq", "Romantis", 2014, "ISBN004", "Dipinjam"}
	koleksi.data[4] = Buku{"CantikItuLuka", "EkaKurniawan", "Novel", 2002, "ISBN005", "Tersedia"}
	koleksi.data[5] = Buku{"Pulang", "TereLiye", "Fiksi", 2015, "ISBN006", "Tersedia"}
	koleksi.data[6] = Buku{"AyatAyatCinta", "Habiburrahman", "Religi", 2004, "ISBN007", "Dipinjam"}
	koleksi.data[7] = Buku{"RonggengDukuhParuk", "AhmadTohari", "Sastra", 1982, "ISBN008", "Tersedia"}
	koleksi.data[8] = Buku{"PerahuKertas", "DewiLestari", "Romantis", 2009, "ISBN009", "Dipinjam"}
	koleksi.data[9] = Buku{"Supernova", "DewiLestari", "SainsFiksi", 2001, "ISBN010", "Tersedia"}

	koleksi.n = 10
}

func inputBuku(koleksi *KoleksiBuku) {
	// I.S. koleksi mungkin sudah berisi buku sebelumnya
	// F.S. satu buku baru ditambahkan ke koleksi
	if koleksi.n >= MAX {
		fmt.Println("Koleksi sudah penuh!")
		return
	}

	var judul, pengarang, isbn, kategori, status string
	var tahun int

	fmt.Print("Masukkan Judul     : ")
	fmt.Scan(&judul)
	fmt.Print("Masukkan Pengarang : ")
	fmt.Scan(&pengarang)
	fmt.Print("Masukkan Kategori  : ")
	fmt.Scan(&kategori)
	fmt.Print("Masukkan Tahun Terbit : ")
	fmt.Scan(&tahun)
	fmt.Print("Masukkan ISBN      : ")
	fmt.Scan(&isbn)
	fmt.Print("Masukkan Status (Tersedia/Dipinjam) : ")
	fmt.Scan(&status)
	idx := cariISBN(koleksi, isbn, koleksi.n)
	if idx == -1{
		koleksi.data[koleksi.n].judul = judul
		koleksi.data[koleksi.n].pengarang = pengarang
		koleksi.data[koleksi.n].kategori = kategori
		koleksi.data[koleksi.n].tahunTerbit = tahun
		koleksi.data[koleksi.n].isbn = isbn
		koleksi.data[koleksi.n].status = status
		koleksi.n = koleksi.n + 1
	
		fmt.Println("Buku berhasil ditambahkan!")
	} else {
		fmt.Println("Buku dengan ISBN", isbn, "sudah terdaftar sebelumnya.")
	}
}

func cariISBN(koleksi *KoleksiBuku, isbn string, n int)int{
	// I.S. koleksi berisi n buku
	// F.S. indeks buku dengan ISBN yang dicari dikembalikan, atau -1 jika tidak ditemukan
	var found, k int
	found = -1
	k = 0 
	for found == -1 && k < n{
		if koleksi.data[k].isbn == isbn{
			found = k
		}
		k++
	}
	return found
}

func menuTampil(koleksi KoleksiBuku) {
	var pilih int

	fmt.Println("\n=== MENU TAMPIL ===")
	fmt.Println("1. Semua Buku")
	fmt.Println("2. Buku Tersedia")
	fmt.Println("3. Buku Dipinjam")
	fmt.Print("Pilih : ")
	fmt.Scan(&pilih)

	switch pilih {

	case 1:
		tampilkanBuku(koleksi)

	case 2:
		tampilBukuTersedia(koleksi)

	case 3:
		tampilBukuDipinjam(koleksi)

	default:
		fmt.Println("Pilihan tidak valid.")
	}
}

func tampilBukuTersedia(koleksi KoleksiBuku) {
	// I.S. koleksi berisi n buku
	// F.S. semua buku dengan status Tersedia ditampilkan

	var i int
	var ditemukan bool

	ditemukan = false

	for i = 0; i < koleksi.n; i++ {
		if koleksi.data[i].status == "Tersedia" {
			tampilDetailBuku(koleksi.data[i])
			ditemukan = true
		}
	}

	if !ditemukan {
		fmt.Println("Tidak ada buku tersedia.")
	}
}

func tampilBukuDipinjam(koleksi KoleksiBuku) {
	// I.S. koleksi berisi n buku
	// F.S. semua buku dengan status Dipinjam ditampilkan

	var i int
	var ditemukan bool

	ditemukan = false

	for i = 0; i < koleksi.n; i++ {
		if koleksi.data[i].status == "Dipinjam" {
			tampilDetailBuku(koleksi.data[i])
			ditemukan = true
		}
	}

	if !ditemukan {
		fmt.Println("Tidak ada buku dipinjam.")
	}
}

func tampilDetailBuku(b Buku) {
	fmt.Println("----------------------------------")
	fmt.Println("Judul       :", b.judul)
	fmt.Println("Pengarang   :", b.pengarang)
	fmt.Println("Kategori    :", b.kategori)
	fmt.Println("Tahun Terbit:", b.tahunTerbit)
	fmt.Println("ISBN        :", b.isbn)
	fmt.Println("Status      :", b.status)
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
		tampilDetailBuku(koleksi.data[i])
		i = i + 1
	}
	fmt.Println("============================================================")
}

func selectionSortAscending(koleksi *KoleksiBuku) {
	// I.S. koleksi berisi n buku dalam urutan sembarang
	// F.S. koleksi terurut berdasarkan tahun terbit dari terlama ke terbaru
	var i, j, idxMin int
	var temp Buku

	for i = 0; i < koleksi.n-1; i++ {
		idxMin = i

		for j = i + 1; j < koleksi.n; j++ {
			if koleksi.data[j].tahunTerbit < koleksi.data[idxMin].tahunTerbit {
				idxMin = j
			}
		}

		temp = koleksi.data[i]
		koleksi.data[i] = koleksi.data[idxMin]
		koleksi.data[idxMin] = temp
	}
}

func insertionSortDescending(koleksi *KoleksiBuku) {
	// I.S. koleksi berisi n buku dalam urutan sembarang
	// F.S. koleksi terurut berdasarkan tahun terbit dari terbaru ke terlama
	var i, j int
	var temp Buku

	for i = 1; i < koleksi.n; i++ {
		temp = koleksi.data[i]
		j = i - 1

		for j >= 0 && koleksi.data[j].tahunTerbit < temp.tahunTerbit {
			koleksi.data[j+1] = koleksi.data[j]
			j--
		}

		koleksi.data[j+1] = temp
	}
}

func sortJudul(koleksi *KoleksiBuku) {
	// I.S. koleksi berisi n buku dalam urutan sembarang
	// F.S. koleksi terurut ascending berdasarkan judul menggunakan Selection Sort
	var i, j, idxMin int
	var temp Buku

	for i = 0; i < koleksi.n-1; i++ {
		idxMin = i

		for j = i + 1; j < koleksi.n; j++ {
			if koleksi.data[j].judul < koleksi.data[idxMin].judul {
				idxMin = j
			}
		}

		temp = koleksi.data[i]
		koleksi.data[i] = koleksi.data[idxMin]
		koleksi.data[idxMin] = temp
	}
}

func binarySearch(koleksi KoleksiBuku, judul string) int {
	// I.S. koleksi terurut ascending berdasarkan judul
	// F.S. mengembalikan indeks buku jika ditemukan, -1 jika tidak

	var left int
	var right int
	var mid int

	left = 0
	right = koleksi.n - 1

	for left <= right {
		mid = (left + right) / 2

		if koleksi.data[mid].judul == judul {
			return mid
		} else if koleksi.data[mid].judul < judul {
			left = mid + 1
		} else {
			right = mid - 1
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
		fmt.Println("Kategori    :", koleksi.data[idx].kategori)
		fmt.Println("Tahun Terbit:", koleksi.data[idx].tahunTerbit)
		fmt.Println("ISBN        :", koleksi.data[idx].isbn)
		fmt.Println("Status      :", koleksi.data[idx].status)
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

func updateBuku(koleksi *KoleksiBuku) {
	// I.S. koleksi berisi n buku dan ISBN buku yang akan diubah diberikan oleh pengguna
	// F.S. data buku dengan ISBN yang sesuai berhasil diperbarui
	var isbn string
	var idx int

	fmt.Print("Masukkan ISBN buku yang ingin diupdate: ")
	fmt.Scan(&isbn)

	idx = cariISBN(koleksi, isbn, koleksi.n)

	if idx == -1 {
		fmt.Println("Buku tidak ditemukan.")
		return
	}

	fmt.Println("Data buku ditemukan.")
	fmt.Print("Judul baru          : ")
	fmt.Scan(&koleksi.data[idx].judul)
	fmt.Print("Pengarang baru      : ")
	fmt.Scan(&koleksi.data[idx].pengarang)
	fmt.Print("Kategori baru      : ")
	fmt.Scan(&koleksi.data[idx].kategori)
	fmt.Print("Tahun Terbit baru  : ")
	fmt.Scan(&koleksi.data[idx].tahunTerbit)
	fmt.Print("Status baru        : ")
	fmt.Scan(&koleksi.data[idx].status)

	fmt.Println("Data buku berhasil diperbarui!")
}

func hapusBuku(koleksi *KoleksiBuku) {
	// I.S. koleksi berisi n buku dan ISBN buku yang akan dihapus diberikan oleh pengguna
	// F.S. data buku dengan ISBN yang sesuai dihapus dari koleksi dan jumlah buku berkurang satu
	var isbn string
	var idx int
	var i int

	fmt.Print("Masukkan ISBN buku yang ingin dihapus: ")
	fmt.Scan(&isbn)

	idx = cariISBN(koleksi, isbn, koleksi.n)

	if idx == -1 {
		fmt.Println("Buku tidak ditemukan.")
		return
	}

	for i = idx; i < koleksi.n-1; i++ {
		koleksi.data[i] = koleksi.data[i+1]
	}

	koleksi.n--

	fmt.Println("Buku berhasil dihapus!")
}

func menuCari(koleksi KoleksiBuku) {
	// I.S. koleksi berisi n buku
	// F.S. pencarian dilakukan sesuai pilihan pengguna

	var pilih int
	var idx int
	var judul string
	var isbn string

	fmt.Println("\n=== MENU PENCARIAN ===")
	fmt.Println("1. Cari Berdasarkan Judul")
	fmt.Println("2. Cari Berdasarkan ISBN")
	fmt.Println("3. Cari Berdasarkan Pengarang")
	fmt.Println("4. Cari Berdasarkan Kategori")
	fmt.Print("Pilih : ")
	fmt.Scan(&pilih)

	switch pilih {
	case 1:
		fmt.Print("Masukkan Judul : ")
		fmt.Scan(&judul)

		sortJudul(&koleksi)
		idx = binarySearch(koleksi, judul)

		tampilkanHasil(koleksi, idx)
	case 2:
		fmt.Print("Masukkan ISBN : ")
		fmt.Scan(&isbn)

		idx = cariISBN(&koleksi, isbn, koleksi.n)

		tampilkanHasil(koleksi, idx)
	case 3:
		cariPengarang(koleksi)
	case 4:
		cariKategori(koleksi)
	default:
		fmt.Println("Pilihan tidak valid.")
	}
}

func cariPengarang(koleksi KoleksiBuku) {
	// I.S. koleksi berisi n buku
	// F.S. semua buku dengan pengarang yang dicari ditampilkan

	var nama string
	var i int
	var ditemukan bool

	fmt.Print("Masukkan Pengarang : ")
	fmt.Scan(&nama)

	ditemukan = false

	for i = 0; i < koleksi.n; i++ {

		if koleksi.data[i].pengarang == nama {
			tampilDetailBuku(koleksi.data[i])
			ditemukan = true
		}
	}

	if !ditemukan {
		fmt.Println("Buku tidak ditemukan.")
	}
}

func cariKategori(koleksi KoleksiBuku) {
	// I.S. koleksi berisi n buku
	// F.S. semua buku dengan kategori yang dicari ditampilkan

	var kategori string
	var i int
	var ditemukan bool

	fmt.Print("Masukkan Kategori : ")
	fmt.Scan(&kategori)

	ditemukan = false

	for i = 0; i < koleksi.n; i++ {

		if koleksi.data[i].kategori == kategori {
			tampilDetailBuku(koleksi.data[i])
			ditemukan = true
		}
	}

	if !ditemukan {
		fmt.Println("Buku tidak ditemukan.")
	}
}

func statistikKategori(koleksi KoleksiBuku) {
	// I.S. koleksi berisi n data buku dengan kategori yang sudah terisi
	// F.S. statistik koleksi dan jumlah buku untuk setiap kategori ditampilkan

	var kategori [MAX]string
	var jumlah [MAX]int
	var banyakKategori int
	var i, j int
	var ditemukan bool

	var totalBuku int
	var bukuTersedia int
	var bukuDipinjam int

	totalBuku = hitungBuku(koleksi, 0)
	bukuTersedia = hitungTersedia(koleksi, 0)
	bukuDipinjam = hitungDipinjam(koleksi, 0)

	banyakKategori = 0

	for i = 0; i < koleksi.n; i++ {

		ditemukan = false
		for j = 0; j < banyakKategori; j++ {

			if kategori[j] == koleksi.data[i].kategori {
				jumlah[j]++
				ditemukan = true
			}
		}

		if !ditemukan {
			kategori[banyakKategori] = koleksi.data[i].kategori
			jumlah[banyakKategori] = 1
			banyakKategori++
		}
	}

	fmt.Println()
	fmt.Println("===== STATISTIK PERPUSTAKAAN =====")
	fmt.Println()

	fmt.Println("Total Buku      :", totalBuku)
	fmt.Println("Buku Tersedia   :", bukuTersedia)
	fmt.Println("Buku Dipinjam   :", bukuDipinjam)

	fmt.Println()
	fmt.Println("===== STATISTIK KATEGORI =====")
	fmt.Println()

	for i = 0; i < banyakKategori; i++ {
		fmt.Printf("%-15s : %d\n", kategori[i], jumlah[i])
	}
}

func hitungTersedia(koleksi KoleksiBuku, i int) int {
	// I.S. i adalah indeks awal penghitungan
	// F.S. mengembalikan jumlah buku yang tersedia secara rekursif

	if i >= koleksi.n {
		return 0
	}

	if koleksi.data[i].status == "Tersedia" {
		return 1 + hitungTersedia(koleksi, i+1)
	}

	return hitungTersedia(koleksi, i+1)
}

func hitungDipinjam(koleksi KoleksiBuku, i int) int {
	// I.S. i adalah indeks awal penghitungan
	// F.S. mengembalikan jumlah buku yang dipinjam secara rekursif

	if i >= koleksi.n {
		return 0
	}

	if koleksi.data[i].status == "Dipinjam" {
		return 1 + hitungDipinjam(koleksi, i+1)
	}

	return hitungDipinjam(koleksi, i+1)
}

func menuSort(koleksi *KoleksiBuku) {
	// I.S. koleksi berisi n buku
	// F.S. koleksi terurut sesuai pilihan pengguna

	var pilih int

	fmt.Println("\n=== MENU SORTING ===")
	fmt.Println("1. Tahun Terbit Ascending (Selection Sort)")
	fmt.Println("2. Tahun Terbit Descending (Insertion Sort)")
	fmt.Println("3. Judul Ascending (Selection Sort)")
	fmt.Print("Pilih : ")
	fmt.Scan(&pilih)

	switch pilih {

	case 1:
		selectionSortAscending(koleksi)
		fmt.Println("Data berhasil diurutkan berdasarkan tahun terbit ascending.")
	case 2:
		insertionSortDescending(koleksi)
		fmt.Println("Data berhasil diurutkan berdasarkan tahun terbit descending.")
	case 3:
		sortJudul(koleksi)
		fmt.Println("Data berhasil diurutkan berdasarkan judul.")
	default:
		fmt.Println("Pilihan tidak valid.")
	}
}

func pengarangTerbanyak(koleksi KoleksiBuku) {
	// I.S. koleksi berisi n buku
	// F.S. pengarang dengan jumlah buku terbanyak ditampilkan

	var pengarang [MAX]string
	var jumlah [MAX]int

	var banyakPengarang int
	var i, j int
	var ditemukan bool
	var idxMax int

	banyakPengarang = 0

	for i = 0; i < koleksi.n; i++ {

		ditemukan = false
		for j = 0; j < banyakPengarang; j++ {

			if pengarang[j] == koleksi.data[i].pengarang {
				jumlah[j]++
				ditemukan = true
			}
		}

		if !ditemukan {
			pengarang[banyakPengarang] = koleksi.data[i].pengarang
			jumlah[banyakPengarang] = 1
			banyakPengarang++
		}
	}

	idxMax = 0

	for i = 1; i < banyakPengarang; i++ {

		if jumlah[i] > jumlah[idxMax] {
			idxMax = i
		}
	}

	fmt.Println("===== PENGARANG TERBANYAK =====")
	fmt.Println("Pengarang :", pengarang[idxMax])
	fmt.Println("Jumlah Buku :", jumlah[idxMax])
}

func kategoriTerbanyak(koleksi KoleksiBuku) {
	// I.S. koleksi berisi n buku
	// F.S. kategori dengan jumlah buku terbanyak ditampilkan

	var kategori [MAX]string
	var jumlah [MAX]int

	var banyakKategori int
	var i, j int
	var ditemukan bool
	var idxMax int

	banyakKategori = 0

	for i = 0; i < koleksi.n; i++ {

		ditemukan = false
		for j = 0; j < banyakKategori; j++ {
			if kategori[j] == koleksi.data[i].kategori {
				jumlah[j]++
				ditemukan = true
			}
		}

		if !ditemukan {
			kategori[banyakKategori] = koleksi.data[i].kategori
			jumlah[banyakKategori] = 1
			banyakKategori++
		}
	}

	idxMax = 0

	for i = 1; i < banyakKategori; i++ {
		if jumlah[i] > jumlah[idxMax] {
			idxMax = i
		}
	}

	fmt.Println("===== KATEGORI TERBANYAK =====")
	fmt.Println("Kategori :", kategori[idxMax])
	fmt.Println("Jumlah Buku :", jumlah[idxMax])
}

func menuAnalisis(koleksi KoleksiBuku) {
	var pilih int

	fmt.Println("\n=== MENU ANALISIS ===")
	fmt.Println("1. Pengarang dengan Buku Terbanyak")
	fmt.Println("2. Kategori Terbanyak")
	fmt.Print("Pilih : ")
	fmt.Scan(&pilih)

	switch pilih {
	case 1:
		pengarangTerbanyak(koleksi)
	case 2:
		kategoriTerbanyak(koleksi)
	default:
		fmt.Println("Pilihan tidak valid.")
	}
}

func main() {
	var koleksi KoleksiBuku
	koleksi.n = 0

	var pilih int
	var lanjut bool
	lanjut = true

	isiDataDummy(&koleksi)
	
	fmt.Println("============================================================")
	fmt.Println("        APLIKASI PENGELOLAAN BUKU PERPUSTAKAAN              ")
	fmt.Println("============================================================")

	for lanjut {
		fmt.Println("\n===== MENU UTAMA =====")
		fmt.Println("1. Tambah Buku")
		fmt.Println("2. Tampilkan Buku")
		fmt.Println("3. Cari Buku")
		fmt.Println("4. Urutkan Buku")
		fmt.Println("5. Statistik")
		fmt.Println("6. Analisis Data")
		fmt.Println("7. Update Buku")
		fmt.Println("8. Hapus Buku")
		fmt.Println("9. Keluar")
		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilih)

		switch pilih {
		case 1:
			inputBuku(&koleksi)
		case 2:
			menuTampil(koleksi)
		case 3:
			menuCari(koleksi)
		case 4:
			if koleksi.n == 0 {
				fmt.Println("Koleksi masih kosong.")
			} else {
				menuSort(&koleksi)
				tampilkanBuku(koleksi)
			}
		case 5:
			statistikKategori(koleksi)
		case 6:
			menuAnalisis(koleksi)
		case 7:
			updateBuku(&koleksi)
		case 8:
			hapusBuku(&koleksi)
		case 9:
			fmt.Println("Terima kasih! Program selesai.")
			lanjut = false
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

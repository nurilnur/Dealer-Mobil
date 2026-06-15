package main

import "fmt"

const MAXP = 100 //Maksimum data pabrikan
const MAXM = 200 //Maksimum data mobil

type Pabrikan struct { //Tipe bentukan
	id     int
	nama   string
	negara string
}

type Mobil struct {
	id            int
	nama          string
	idPabrikan    int
	tahunKeluar   int
	jumlahTerjual int
}

type ArrPabrikan [MAXP]Pabrikan //Alias Type Array
type ArrMobil [MAXM]Mobil

var daftarPabrikan ArrPabrikan //Variabel Global (hanya array utama & counter)
var daftarMobil ArrMobil
var nPabrikan int
var nMobil int

func main() {
	var peran int
	for peran != 3 {
		fmt.Println("\n=================================")
		fmt.Println("      APLIKASI DEALER MOBIL      ")
		fmt.Println("=================================")
		fmt.Println("Masuk sebagai:")
		fmt.Println("1. Admin")
		fmt.Println("2. User")
		fmt.Println("3. Keluar")
		fmt.Print("Pilih: ")
		fmt.Scan(&peran)

		if peran == 1 {
			menuAdmin()
		} else if peran == 2 {
			menuUser()
		} else if peran != 3 {
			fmt.Println("Pilihan tidak valid.")
		}
	}
	fmt.Println("Terima kasih, sampai jumpa!")
}

func menuAdmin() {
	var pilih int
	for pilih != 2 {
		fmt.Println("\n--- Menu Admin ---")
		fmt.Println("1. Tambah Pabrikan")
		fmt.Println("2. Kembali")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilih)

		if pilih == 1 {
			tambahPabrikan()
		} else if pilih != 2 {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func menuUser() {
	var pilih int
	for pilih != 5 {
		fmt.Println("\n--- Menu User ---")
		fmt.Println("1. Kelola Pabrikan")
		fmt.Println("2. Kelola Mobil")
		fmt.Println("3. Cari Data")
		fmt.Println("4. Tampilkan Data Terurut")
		fmt.Println("5. Kembali")
		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilih)

		if pilih == 1 {
			menuKelolaPabrikanUser()
		} else if pilih == 2 {
			menuKelolaMobil()
		} else if pilih == 3 {
			menuCariData()
		} else if pilih == 4 {
			menuTampilUrut()
		} else if pilih != 5 {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func cariIdxPabrikanSeq(id int) int { //Fungsi Cari Index
	idx := -1                        //Mengembalikan index jika ketemu, -1 jika tidak
	i := 0                           //Sequential search pabrikan berdasarkan ID
	for i < nPabrikan && idx == -1 { //Berhenti jika sudah ketemu (idx != -1)
		if daftarPabrikan[i].id == id {
			idx = i
		}
		i++
	}
	return idx
}

func cariIdxMobilSeq(id int) int { //Sequential search mobil berdasarkan ID
	idx := -1
	i := 0
	for i < nMobil && idx == -1 {
		if daftarMobil[i].id == id {
			idx = i
		}
		i++
	}
	return idx
}

func cariIdxPabrikanNama(nama string) int { //Menggunakan sequential search mencari index pabrikan berdasarkan nama
	idx := -1 //Nama harus sama persis / case sensitive
	i := 0
	for i < nPabrikan && idx == -1 {
		if daftarPabrikan[i].nama == nama {
			idx = i
		}
		i++
	}
	return idx
}

func selectionSortPabrikan(arr *ArrPabrikan, n int, asc bool) { //Semua fungsi sorting menerima pointer array agar perubahan urutan berlaku di array yang dikirim
	for i := 0; i < n-1; i++ { //Fungsi Sorting
		idxEkstrem := i              //Parameter asc = true -> urut ascending (kecil ke besar)
		for x := i + 1; x < n; x++ { //			asc = false -> urut descending (besar ke kecil)
			lebihExtrem := false //Mengurutkan array pabrikan berdasarkan nama
			if asc {
				lebihExtrem = arr[x].nama < arr[idxEkstrem].nama //Cari yang lebih kecil
			} else {
				lebihExtrem = arr[x].nama > arr[idxEkstrem].nama //Cari yang lebih besar
			}
			if lebihExtrem {
				idxEkstrem = x //Memperbarui posisi ekstrem
			}
		}
		arr[i], arr[idxEkstrem] = arr[idxEkstrem], arr[i] //Menukar ke posisi yang benar
	}
}

func selectionSortPabrikanJumlahMobil(arr *ArrPabrikan, n int, asc bool) { //Mengurutkan array pabrikan
	for i := 0; i < n-1; i++ { //Berdasarkan jumlah mobil yang dimiliki
		idxEkstrem := i
		for x := i + 1; x < n; x++ {
			jmlY := hitungMobilPabrikan(arr[idxEkstrem].id)
			jmlX := hitungMobilPabrikan(arr[x].id)
			lebihEkstrem := false
			if asc {
				lebihEkstrem = jmlX < jmlY
			} else {
				lebihEkstrem = jmlX > jmlY
			}
			if lebihEkstrem {
				idxEkstrem = x
			}
		}
		arr[i], arr[idxEkstrem] = arr[idxEkstrem], arr[i]
	}
}

func insertionSortMobilTahun(arr *ArrMobil, n int, asc bool) { //Mengurutkan array mobil berdasarkan tahun keluar
	for i := 1; i < n; i++ {
		kunci := arr[i] //Elemen yang akan disisipkan ke posisi yang tepat
		x := i - 1
		lanjut := true
		for x >= 0 && lanjut {
			harusMaju := false
			if asc {
				harusMaju = arr[x].tahunKeluar > kunci.tahunKeluar
			} else {
				harusMaju = arr[x].tahunKeluar < kunci.tahunKeluar
			}
			if harusMaju {
				arr[x+1] = arr[x] //Menggeser elemen ke kanan
				x--
			} else {
				lanjut = false 
			}
		}
		arr[x+1] = kunci
	}
}

func insertionSortMobilNama(arr *ArrMobil, n int, asc bool) { //Mengurutkan array mobil berdasarkan nama
	for i := 1; i < n; i++ {
		kunci := arr[i]
		x := i - 1
		lanjut := true
		for x >= 0 && lanjut {
			harusMaju := false
			if asc {
				harusMaju = arr[x].nama > kunci.nama
			} else {
				harusMaju = arr[x].nama < kunci.nama
			}
			if harusMaju {
				arr[x+1] = arr[x]
				x--
			} else {
				lanjut = false
			}
		}
		arr[x+1] = kunci
	}
}

func selectionSortMobilPenjualan(arr *ArrMobil, n int, asc bool) { //Mengurutkan array mobil berdasarkan jumlah terjual
	for i := 0; i < n-1; i++ {
		idxEkstrem := i
		for x := i + 1; x < n; x++ {
			lebihEkstrem := false
			if asc {
				lebihEkstrem = arr[x].jumlahTerjual < arr[idxEkstrem].jumlahTerjual
			} else {
				lebihEkstrem = arr[x].jumlahTerjual > arr[idxEkstrem].jumlahTerjual
			}
			if lebihEkstrem {
				idxEkstrem = x
			}
		}
		arr[i], arr[idxEkstrem] = arr[idxEkstrem], arr[i]
	}
}

func hitungMobilPabrikan(idPabrikan int) int { //Menghitung berapa jumlah mobil yang dimiliki oleh pabrikan dengan idPabrikan tertentu
	jumlah := 0 //Fungsi Bantu Lainnya
	for i := 0; i < nMobil; i++ {
		if daftarMobil[i].idPabrikan == idPabrikan {
			jumlah++
		}
	}
	return jumlah
}

func cariNamaPabrikan(idPabrikan int) string { //Mengembalikan nama pabrikan berdasarkan ID
	idx := cariIdxPabrikanSeq(idPabrikan) //Digunakan untuk keperluan tampilan di tabel mobil
	if idx != -1 {
		return daftarPabrikan[idx].nama
	}
	return "Tidak Diketahui"
}

func tambahPabrikan() { //Modul: kelola pabrikan
	if nPabrikan >= MAXP { //Menambahkan satu data pabrikan baru ke array global
		fmt.Println("Data pabrikan sudah penuh!")
		return
	}
	var n Pabrikan
	fmt.Print("ID Pabrikan  : ")
	fmt.Scan(&n.id)

	if cariIdxPabrikanSeq(n.id) != -1 { //Cek ID agar tidak duplikat
		fmt.Println("ID sudah ada, gunakan ID lain.")
		return
	}

	fmt.Print("Nama Pabrikan : ")
	fmt.Scan(&n.nama)
	fmt.Print("Negara Asal   : ")
	fmt.Scan(&n.negara)

	daftarPabrikan[nPabrikan] = n
	nPabrikan++
	fmt.Println("Pabrikan berhasil ditambahkan!")
}

func editPabrikan() { //Mengubah nama dan negara pabrikan berdasarkan ID
	var id int
	fmt.Print("Masukkan ID Pabrikan yang akan diedit: ")
	fmt.Scan(&id)

	idx := cariIdxPabrikanSeq(id) //Sequential Search
	if idx == -1 {
		fmt.Println("Pabrikan tidak ditemukan.")
		return
	}

	fmt.Println("Data lama: ")
	fmt.Printf("Nama: %s\n", daftarPabrikan[idx].nama)
	fmt.Printf("Negara: %s\n", daftarPabrikan[idx].negara)
	fmt.Print("Nama baru   : ")
	fmt.Scan(&daftarPabrikan[idx].nama)
	fmt.Print("Negara baru : ")
	fmt.Scan(&daftarPabrikan[idx].negara)
	fmt.Println("Pabrikan berhasil diperbarui!")
}

func hapusPabrikan() { //Menghapus data pabrikan berdasarkan ID
	var id int //Data yang tersisa digeser ke kiri agar array tetap rapat
	fmt.Print("Masukkan ID pabrikan yang akan dihapus: ")
	fmt.Scan(&id)

	idx := cariIdxPabrikanSeq(id)
	if idx == -1 {
		fmt.Println("Pabrikan tidak ditemukan.")
		return
	}

	for i := idx; i < nPabrikan-1; i++ { //Menggeser semua elemen setelah idx satu posisi ke kiri
		daftarPabrikan[i] = daftarPabrikan[i+1]
	}
	nPabrikan--
	fmt.Println("Pabrikan berhasil dihapus!")
}

func tampilSemuaPabrikan() { //Menampilkan seluruh data pabrikan dalam bentuk tabel
	if nPabrikan == 0 {
		fmt.Println("Belum ada data pabrikan.")
		return
	}
	fmt.Println("\n=================== Daftar Pabrikan ===================")
	fmt.Printf("%-5s %-20s %-15s %-12s\n", "ID", "Nama", "Negara", "Jumlah Mobil")
	fmt.Println("-------------------------------------------------------")
	for i := 0; i < nPabrikan; i++ {
		n := daftarPabrikan[i]
		fmt.Printf("%-5d %-20s %-15s %-12d\n", n.id, n.nama, n.negara, hitungMobilPabrikan(n.id))
	}
}

func tambahMobil() { //Menambahkan satu data mobil baru ke array global
	if nMobil >= MAXM { //ID pabrikan yang dimasukkan harus sudah ada di daftarPabrikan
		fmt.Println("Data mobil sudah penuh!")
		return
	}
	var m Mobil
	fmt.Print("ID Mobil        : ")
	fmt.Scan(&m.id)

	if cariIdxMobilSeq(m.id) != -1 {
		fmt.Println("ID sudah ada, gunakan ID lain.")
		return
	}

	fmt.Print("Nama Mobil      : ")
	fmt.Scan(&m.nama)
	fmt.Print("ID Pabrikan     : ")
	fmt.Scan(&m.idPabrikan)

	if cariIdxPabrikanSeq(m.idPabrikan) == -1 { //validasi: pabrikan harus sudah terdaftar
		fmt.Println("ID Pabrikan tidak ditemukan!")
		return
	}

	fmt.Print("Tahun Keluar    : ")
	fmt.Scan(&m.tahunKeluar)
	fmt.Print("Jumlah Terjual  : ")
	fmt.Scan(&m.jumlahTerjual)

	daftarMobil[nMobil] = m
	nMobil++
	fmt.Println("Mobil berhasil ditambahkan!")
}

func editMobil() { //Mengubah nama, tahun keluar, dan jumlah terjual mobil
	var id int //Berdasarkan ID
	fmt.Print("Masukkan ID mobil yang akan diedit: ")
	fmt.Scan(&id)

	idx := cariIdxMobilSeq(id)
	if idx == -1 {
		fmt.Println("Mobil tidak ditemukan.")
		return
	}

	fmt.Printf("Data lama - Nama: %s, Tahun: %d, Terjual: %d\n", daftarMobil[idx].nama, daftarMobil[idx].tahunKeluar, daftarMobil[idx].jumlahTerjual)
	fmt.Print("Nama baru        : ")
	fmt.Scan(&daftarMobil[idx].nama)
	fmt.Print("Tahun keluar baru: ")
	fmt.Scan(&daftarMobil[idx].tahunKeluar)
	fmt.Print("Jumlah terjual   : ")
	fmt.Scan(&daftarMobil[idx].jumlahTerjual)
	fmt.Println("Mobil berhasil diperbarui!")
}

func hapusMobil() { //Menghapus data mobil berdasarkan ID
	var id int //Data yang tersisa digeser ke kiri agar array tetap rapat
	fmt.Print("Masukkan ID mobil yang akan dihapus: ")
	fmt.Scan(&id)

	idx := cariIdxMobilSeq(id)
	if idx == -1 {
		fmt.Println("Mobil tidak ditemukan.")
		return
	}

	for i := idx; i < nMobil-1; i++ {
		daftarMobil[i] = daftarMobil[i+1]
	}
	nMobil--
	fmt.Println("Mobil berhasil dihapus!")
}

func tampilSemuaMobil() { //Menampilkan seluruh data mobil dalam bentuk tabel
	if nMobil == 0 {
		fmt.Println("Belum ada data mobil.")
		return
	}
	fmt.Println("\n========================= Daftar Mobil =========================")
	fmt.Printf("%-5s %-20s %-20s %-6s %-10s\n", "ID", "Nama", "Pabrikan", "Tahun", "Terjual")
	fmt.Println("--------------------------------------------------------------")
	for i := 0; i < nMobil; i++ {
		m := daftarMobil[i]
		fmt.Printf("%-5d %-20s %-20s %-6d %-10d\n", m.id, m.nama, cariNamaPabrikan(m.idPabrikan), m.tahunKeluar, m.jumlahTerjual)
	}
}

func cariMobilNamaPabrikan() { //Menampilkan semua mobil milik pabrikan tertentu
	var nama string                       //Func Pencarian
	fmt.Print("Masukkan nama pabrikan: ") //Pabrikan dicari berdasarkan nama
	fmt.Scan(&nama)

	idxP := cariIdxPabrikanNama(nama)
	if idxP == -1 {
		fmt.Println("Pabrikan tidak ditemukan.")
		return
	}

	idPabrikan := daftarPabrikan[idxP].id
	ketemu := false
	fmt.Printf("\n=== Mobil dari Pabrikan: %s ===\n", nama)
	fmt.Printf("%-5s %-20s %-6s %-10s\n", "ID", "Nama", "Tahun", "Terjual")
	fmt.Println("------------------------------------------")

	for i := 0; i < nMobil; i++ { //tampilkan semua mobil yang idPabrikannya cocok
		if daftarMobil[i].idPabrikan == idPabrikan {
			m := daftarMobil[i]
			fmt.Printf("%-5d %-20s %-6d %-10d\n", m.id, m.nama, m.tahunKeluar, m.jumlahTerjual)
			ketemu = true
		}
	}

	if !ketemu {
		fmt.Println("Tidak ada mobil dari pabrikan ini.")
	}
}

func cariDetailMobil() { //Menampilkan detail lengkap satu mobil berdasarkan nama
	var nama string
	fmt.Print("Masukkan nama mobil: ")
	fmt.Scan(&nama)

	idx := -1
	i := 0
	for i < nMobil && idx == -1 {
		if daftarMobil[i].nama == nama {
			idx = i
		}
		i++
	}

	if idx == -1 {
		fmt.Println("Mobil tidak ditemukan.")
		return
	}

	m := daftarMobil[idx]
	fmt.Println("\n=== Detail Mobil ===")
	fmt.Printf("%-15s : %d\n", "ID", m.id)
	fmt.Printf("%-15s : %s\n", "Nama", m.nama)
	fmt.Printf("%-15s : %s\n", "Pabrikan", cariNamaPabrikan(m.idPabrikan))
	fmt.Printf("%-15s : %d\n", "Tahun Keluar", m.tahunKeluar)
	fmt.Printf("%-15s : %d unit\n", "Terjual", m.jumlahTerjual)
}

func cariMobilBinaryID() { //Mencari detail mobil berdasarkan ID menggunakan binary search
	var temp ArrMobil             //Salin ke array sementara agar hasil asli tidak berubah
	for i := 0; i < nMobil; i++ { //Karena binary search butuh data terurut, array disalin ke temp lalu diurutkan dulu
		temp[i] = daftarMobil[i] //Sehingga data asli (daftarMobil) tidak berubah urutannya
	}
	insertionSortMobilID(&temp, nMobil)

	var id int
	fmt.Print("Masukkan ID mobil: ")
	fmt.Scan(&id)

	low := 0 //Binary search: cek elemen tengah, persempit rentang pencarian
	high := nMobil - 1
	hasil := -1
	for low <= high && hasil == -1 {
		mid := (low + high) / 2
		if temp[mid].id == id {
			hasil = mid
		} else if temp[mid].id < id {
			low = mid + 1 //Cari di separuh kanan
		} else {
			high = mid - 1 //Cari di separuh kiri
		}
	}

	if hasil == -1 {
		fmt.Println("Mobil tidak ditemukan.")
		return
	}

	m := temp[hasil]
	fmt.Println("\n=== Detail Mobil ===")
	fmt.Printf("%-15s : %d\n", "ID", m.id)
	fmt.Printf("%-15s : %s\n", "Nama", m.nama)
	fmt.Printf("%-15s : %s\n", "Pabrikan", cariNamaPabrikan(m.idPabrikan))
	fmt.Printf("%-15s : %d\n", "Tahun Keluar", m.tahunKeluar)
	fmt.Printf("%-15s : %d unit\n", "Terjual", m.jumlahTerjual)
}

func insertionSortMobilID(arr *ArrMobil, n int) { //Mengurutkan array mobil berdasarkan ID secara ascending
	for i := 1; i < n; i++ { //Digunakan sebagai persiapan sebelum binary search
		kunci := arr[i]
		x := i - 1
		lanjut := true
		for x >= 0 && lanjut {
			if arr[x].id > kunci.id {
				arr[x+1] = arr[x]
				x--
			} else {
				lanjut = false
			}
		}
		arr[x+1] = kunci
	}
}

func tampilPabrikanUrut() { //Menampilkan daftar pabrikan dalam urutan tertentu
	if nPabrikan == 0 { //Data disalin ke array temp agar urutan data asli tidak berubah
		fmt.Println("Belum ada data Pabrikan.")
		return
	}

	var temp ArrPabrikan //Salin ke temp agar daftarPabrikan asli tidak ikut berubah urutan
	for i := 0; i < nPabrikan; i++ {
		temp[i] = daftarPabrikan[i]
	}

	var pilihUrut, pilihAsc int
	fmt.Println("Urutkan berdasarkan: ")
	fmt.Println("1. Nama pabrikan")
	fmt.Println("2. Jumlah mobil")
	fmt.Print("Pilih: ")
	fmt.Scan(&pilihUrut)
	fmt.Println("Urutan:")
	fmt.Println("1.Ascending")
	fmt.Println("2. Descending")
	fmt.Print("Pilih: ")
	fmt.Scan(&pilihAsc)

	asc := pilihAsc == 1

	if pilihUrut == 1 {
		selectionSortPabrikan(&temp, nPabrikan, asc)
	} else {
		selectionSortPabrikanJumlahMobil(&temp, nPabrikan, asc)
	}

	fmt.Println("\n=================== Daftar Pabrikan ===================")
	fmt.Printf("%-5s %-20s %-15s %-12s\n", "ID", "Nama", "Negara", "Jumlah Mobil")
	fmt.Println("-------------------------------------------------------")
	for i := 0; i < nPabrikan; i++ {
		p := temp[i]
		fmt.Printf("%-5d %-20s %-15s %-12d\n", p.id, p.nama, p.negara, hitungMobilPabrikan(p.id))
	}
}

func tampilMobilUrut() { //Menampilkan daftar mobil dalam urutan tertentu
	if nMobil == 0 { //Data disalin ke array temp agar urutan data asli tidak berubah
		fmt.Println("Belum ada data mobil.")
		return
	}

	var temp ArrMobil //Salin ke temp agar daftarMobil asli tidak ikut berubah urutan
	for i := 0; i < nMobil; i++ {
		temp[i] = daftarMobil[i]
	}
	var pilihUrut, pilihAsc int
	fmt.Println("Urutkan berdasarkan: ")
	fmt.Println("1. Tahun Keluar")
	fmt.Println("2. Nama mobil")
	fmt.Println("3. Nama Pabrikan")
	fmt.Println("4. Jumlah terjual")
	fmt.Print("Pilih: ")
	fmt.Scan(&pilihUrut)
	fmt.Println("Urutan:")
	fmt.Println("1. Ascending")
	fmt.Println("2. Descending")
	fmt.Print("Pilih: ")
	fmt.Scan(&pilihAsc)

	asc := pilihAsc == 1

	if pilihUrut == 1 {
		insertionSortMobilTahun(&temp, nMobil, asc)
	} else if pilihUrut == 2 {
		insertionSortMobilNama(&temp, nMobil, asc)
	} else if pilihUrut == 3 {
		insertionSortMobilNamaPabrikan(&temp, nMobil, asc)
	} else {
		selectionSortMobilPenjualan(&temp, nMobil, asc)
	}

	fmt.Println("\n=================== Daftar Mobil ===================")
	fmt.Printf("%-5s %-20s %-20s %-6s %-10s\n", "ID", "Nama", "Pabrikan", "Tahun", "Terjual")
	fmt.Println("------------------------------------------------------------------")
	for i := 0; i < nMobil; i++ {
		m := temp[i]
		fmt.Printf("%-5d %-20s %-20s %-6d %-10d\n", m.id, m.nama, cariNamaPabrikan(m.idPabrikan), m.tahunKeluar, m.jumlahTerjual)
	}
}

func insertionSortMobilNamaPabrikan(arr *ArrMobil, n int, asc bool) { //Insertion sort mobil berdasarkan nama pabrikan
	for i := 1; i < n; i++ {
		kunci := arr[i]
		namaKunci := cariNamaPabrikan(kunci.idPabrikan)
		x := i - 1
		lanjut := true
		for x >= 0 && lanjut {
			namaCurr := cariNamaPabrikan(arr[x].idPabrikan)
			harusMaju := false
			if asc {
				harusMaju = namaCurr > namaKunci
			} else {
				harusMaju = namaCurr < namaKunci
			}
			if harusMaju {
				arr[x+1] = arr[x]
				x--
			} else {
				lanjut = false
			}
		}
		arr[x+1] = kunci
	}
}

func tampilTop3Mobil() { //Menampilkan 3 mobil dengan jumlah terjual tertinggi
	if nMobil == 0 { //Menggunakan election sort descending lalu ambil 3 teratas
		fmt.Println("Belum ada data mobil.")
		return
	}

	var temp ArrMobil
	for i := 0; i < nMobil; i++ {
		temp[i] = daftarMobil[i]
	}
	selectionSortMobilPenjualan(&temp, nMobil, false) //Descending

	batas := 3 //Jika data kurang dari 3, tampilkan sesuati jumlah yang ada
	if nMobil < 3 {
		batas = nMobil
	}

	fmt.Println("\n=== Top 3 Mobil Terlaris ===")
	fmt.Printf("%-5s %-20s %-20s %-10s\n", "No", "Nama Mobil", "Pabrikan", "Terjual")
	fmt.Println("---------------------------------------------------")
	for i := 0; i < batas; i++ {
		m := temp[i]
		fmt.Printf("%-5d %-20s %-20s %-10d\n", i+1, m.nama, cariNamaPabrikan(m.idPabrikan), m.jumlahTerjual)
	}
}

func tampilTop3Pabrikan() { //Menampilkan 3 pabrikan dengan total penjualan tertinggi
	if nPabrikan == 0 { //total penjualan: jumlah semua unit terjual dari seluruh mobil pabrikan tsb
		fmt.Println("Belum ada data pabrikan.")
		return
	}

	var temp ArrPabrikan
	for i := 0; i < nPabrikan; i++ {
		temp[i] = daftarPabrikan[i]
	}

	for i := 0; i < nPabrikan; i++ { //Manual berdasarkan total penjualan(descending)
		idxMax := i
		for x := i + 1; x < nPabrikan; x++ {
			totalX := hitungTotalPenjualanPabrikan(temp[x].id)
			totalMax := hitungTotalPenjualanPabrikan(temp[idxMax].id)
			if totalX > totalMax {
				idxMax = x
			}
		}
		temp[i], temp[idxMax] = temp[idxMax], temp[i]
	}

	batas := 3
	if nPabrikan < 3 {
		batas = nPabrikan
	}
	fmt.Println("\n=== Top 3 Pabrikan Terlaris ===")
	fmt.Printf("%-5s %-20s %-10s\n", "No", "Pabrikan", "Total Terjual")
	fmt.Println("---------------------------------------")
	for i := 0; i < batas; i++ {
		n := temp[i]
		fmt.Printf("%-5d %-20s %-10d\n", i+1, n.nama, hitungTotalPenjualanPabrikan(n.id))
	}
}

func hitungTotalPenjualanPabrikan(idPabrikan int) int { //Menghitung total penjualan semua mobil dari satu pabrikan
	total := 0
	for i := 0; i < nMobil; i++ {
		if daftarMobil[i].idPabrikan == idPabrikan {
			total += daftarMobil[i].jumlahTerjual
		}
	}
	return total
}

func menuKelolaPabrikanUser() { //Func Menu
	var pilih int //Menampilkan sub-menu untuk operasi CRUD pabrikan
	for pilih != 4 {
		fmt.Println("\n--- Kelola Pabrikan ---")
		fmt.Println("1. Edit Pabrikan")
		fmt.Println("2. Hapus Pabrikan")
		fmt.Println("3. Tampilkan Semua Pabrikan")
		fmt.Println("4. Kembali")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilih)

		if pilih == 1 {
			editPabrikan()
		} else if pilih == 2 {
			hapusPabrikan()
		} else if pilih == 3 {
			tampilSemuaPabrikan()
		} else if pilih != 4 {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func menuKelolaMobil() { //Menampilkan sub menu untuk operasi CRUD mobil
	var pilih int
	for pilih != 5 {
		fmt.Println("\n--- Kelola Mobil ---")
		fmt.Println("1. Tambah Mobil")
		fmt.Println("2. Edit Mobil")
		fmt.Println("3. Hapus Mobil")
		fmt.Println("4. Tampilkan Semua Mobil")
		fmt.Println("5. Kembali")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilih)

		if pilih == 1 {
			tambahMobil()
		} else if pilih == 2 {
			editMobil()
		} else if pilih == 3 {
			hapusMobil()
		} else if pilih == 4 {
			tampilSemuaMobil()
		} else if pilih != 5 {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func menuCariData() { //Menampilkan sub-menu pencarian data mobil
	var pilih int
	for pilih != 4 {
		fmt.Println("\n--- Pencarian Data ---")
		fmt.Println("1. Cari mobil berdasarkan nama pabrikan")
		fmt.Println("2. Cari detail mobil berdasarkan nama")
		fmt.Println("3. Cari mobil berdasarkan ID")
		fmt.Println("4. Kembali")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilih)

		if pilih == 1 {
			cariMobilNamaPabrikan()
		} else if pilih == 2 {
			cariDetailMobil()
		} else if pilih == 3 {
			cariMobilBinaryID()
		} else if pilih != 4 {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func menuTampilUrut() { //Menampilkan sub menu untuk ,menampilkan data terurut dan top 3
	var pilih int
	for pilih != 5 {
		fmt.Println("\n-------- Tampilkan Data Terurut --------")
		fmt.Println("1. Pabrikan ")
		fmt.Println("2. Mobil ")
		fmt.Println("3. Top 3 Mobil Terlaris")
		fmt.Println("4. Top 3 Pabrikan Terlaris")
		fmt.Println("5. Kembali")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilih)

		if pilih == 1 {
			tampilPabrikanUrut()
		} else if pilih == 2 {
			tampilMobilUrut()
		} else if pilih == 3 {
			tampilTop3Mobil()
		} else if pilih == 4 {
			tampilTop3Pabrikan()
		} else if pilih != 5 {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

package main
import "fmt"

const NMAX int = 1000

type Lapangan struct {
	ID int
	Nama string
	Harga int
}
type tabLapangan [NMAX]Lapangan

type Penyewa struct {
	ID int
	Nama string
	NoHP string
}
type tabPenyewa [NMAX]Penyewa

type Jadwal struct {
	IDLapangan int
	IDPenyewa int
	JMulai int
	JSelesai int
	Status string
	TotalBayar int
}
type tabJadwal [NMAX]Jadwal

func cariIndexLapangan(T tabLapangan, nLapangan int, id int)int {
	var i int
	
	for i = 0; i < nLapangan; i++ {
		if T[i].ID == id {
			return i
		}
	}
	return -1
}

func tambahLapangan(T *tabLapangan, n *int){
	var id int
	var nama string
	var harga int
	var idx int
	
	
	if *n >= NMAX {
		fmt.Println("Data Penuh")
	} else {
		fmt.Print("ID Lapangan :")
		fmt.Scan(&id)
		
		idx = cariIndexLapangan(*T, *n, id)
		if idx == -1 {
			fmt.Print("Nama : ")
			fmt.Scan(&nama)
			fmt.Print("Harga : ")
			fmt.Scan(&harga)
			
			T[*n].ID = id
			T[*n].Nama = nama
			T[*n].Harga = harga
			*n = *n + 1
			
			fmt.Println("Data Berhasil Ditambahkan")
		} else {
			fmt.Println("Error : Data Duplikat")
		}
	}
}

func tampilLapangan(T tabLapangan, n int) {
    var i int
	
	if n == 0 {
		fmt.Println("Belum Ada Data")
	} else {
		
		fmt.Println("===== DATA LAPANGAN =====") 

		for i = 0; i < n; i++ {
			fmt.Printf("ID Lapangan : %d\n", T[i].ID)
			fmt.Printf("Nama : %s\n", T[i].Nama)
			fmt.Printf("Harga : %d\n", T[i].Harga)
			fmt.Println()
			fmt.Println("------------------------")
		}
	}
}

func main() {
	var dataLapangan tabLapangan
	var nLapangan int
	var pilihan int

	pilihan = -1
	for pilihan != 0 {

		fmt.Println()
		fmt.Println("===== FUTSAL BOOK =====")
		fmt.Println("1. Tambah Lapangan")
		fmt.Println("2. Tampil Lapangan")
		fmt.Println("0. Keluar")
		fmt.Print("Input : ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			tambahLapangan(&dataLapangan, &nLapangan)
		} else if pilihan == 2 {
			tampilLapangan(dataLapangan, nLapangan)
		} else if pilihan == 0 {
			fmt.Println("Program selesai")
		} else {
			fmt.Println("Pilihan tidak valid")
		}
	}
}


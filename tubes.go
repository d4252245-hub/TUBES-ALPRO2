package main

import "fmt"
const nmax int=100
type jadwal struct{
	 hari string
	 matkul string
	 jamaw, menitaw int
	 jamak,menitak int
	 tambah bool
}
type jdl [nmax]jadwal

func main(){
	var x jdl
	var loop,user,opmin bool
	var a,opad,opus int
	var n,i,totmat int
	var k,p,inhar string
	loop=true
	opmin=true
	totmat=0
	dataasli(&x, &totmat)
	for loop==true{
		fmt.Println("─────────────────────────────────────────────")
		fmt.Println("│               SELAMAT DATANG              │")
		fmt.Println("─────────────────────────────────────────────")
		fmt.Print("USERNAME :")
		fmt.Scan(&k)
		fmt.Print("PASSWORD :")
		fmt.Scan(&p)
		if k == "admin12345" && p == "admin12345" {
			for opmin==true{
				fmt.Println("──── MENU ADMIN ────")
				fmt.Println("1. Menambahkan Data Jadwal Baru")
				fmt.Println("2. Mengubah Data Jadwal Tambahan")
				fmt.Println("3. Menghapus Data Jadwal")
				fmt.Println("4. Cari Jadwal Kuliah")
				fmt.Println("5. Lihat Semua Jadwal (Tabel)")
				fmt.Println("6. Logout (Kembali ke Tampilan Awal)")
				fmt.Print("Pilih opsi (1-6): ")
				fmt.Scan(&opad)
				if opad==1{
					fmt.Print("Jumlah Data Input: ")
					fmt.Scan(&n)
					for i = 0; i < n; i++ {
						fmt.Printf("\n--- Input Data ke-%d ---\n", i+1)
						fmt.Print("Masukkan Hari     : ")
						fmt.Scan(&inhar)
						fmt.Print("Jumlah Matkul     : ")
						fmt.Scan(&a)
						inputmatkul(&x, a, inhar, &totmat)
				
					}
				sortingmatkul(&x, totmat)
				tabeldata(&x, totmat)
				}else if opad==2{
					ubahdata(&x, totmat)
					sortingmatkul2(&x,totmat) 
					tabeldata(&x, totmat)
				}else if opad==3{
					hapusdata(&x, &totmat)
					sortingmatkul(&x, totmat)
					tabeldata(&x, totmat)
				}else if opad==4{
					menucari(&x, totmat)
				}else if opad==5{
					tabeldata(&x, totmat)
				}else if opad==6{
					opmin = false
					fmt.Println("Berhasil keluar dari mode Admin.")
				}else{
					fmt.Println("Opsi tidak valid!")
				}
			}
		}else{
			user =true
			for user{
				fmt.Println("─────────────────────────────────────────────")
				fmt.Println("                    MENU USER            ")
				fmt.Println("─────────────────────────────────────────────")
				fmt.Println("1. Lihat Semua Jadwal")
				fmt.Println("2. Cari Jadwal Kuliah")
				fmt.Println("3. Logout")
				fmt.Print("Pilih opsi (1-3): ")
				fmt.Scan(&opus)
				if opus==1{
					tabeldata(&x,totmat)
				}else if opus==2{
					menucari(&x, totmat)
				}else if opus==3{
					user=false
					loop=false
				}else{
					fmt.Println("Opsi tidak valid!")
				}
			}
			
		}
	}
	
}
func ubahdata(x *jdl, totmat int) {
	var dicari string
	var ketemu bool
	var low,mid,high,idx int
	if totmat == 0 {
		fmt.Println("Data kosong!")
		return
	}
	fmt.Print("Masukkan nama matkul tambahan yang ingin diubah: ")
	fmt.Scan(&dicari)
	low = 0
	high = totmat - 1
	idx = -1
	ketemu = false 

	// Proses Binary Search
	for low <= high && ketemu==false {
		mid = low + (high-low)/2

		if x[mid].matkul == dicari {
			idx = mid
			ketemu = true // Menghentikan perulangan secara natural
		} else if x[mid].matkul < dicari {
			low = mid + 1 // Cari di sebelah kanan
		} else {
			high = mid - 1 // Cari di sebelah kiri
		}
	}
	if ketemu==true {
		if x[idx].tambah {
			fmt.Println("\nData ditemukan! Masukkan perubahan data baru:")
			fmt.Print("Masukkan Hari baru       : ")
			fmt.Scan(&x[idx].hari)
			fmt.Print("Masukkan Matkul baru     : ")
			fmt.Scan(&x[idx].matkul)
			fmt.Print("Masukkan jam awal baru   : ")
			fmt.Scan(&x[idx].jamaw)
			fmt.Print("Masukkan menit awal baru : ")
			fmt.Scan(&x[idx].menitaw)
			fmt.Print("Masukkan jam akhir baru  : ")
			fmt.Scan(&x[idx].jamak)
			fmt.Print("Masukkan menit akhir baru: ")
			fmt.Scan(&x[idx].menitak)
			fmt.Println("Data tambahan berhasil diperbarui!")
		} else {
			fmt.Println("Mata kuliah adalah data original")
		}
	} else {
		fmt.Println("Mata kuliah tidak ditemukan")
	}
}
func dataasli(x*jdl,totmat *int){
	x[0] = jadwal{hari: "SENIN", matkul: "MATVEK", jamaw: 10, menitaw: 30, jamak: 13, menitak: 30}
    x[1] = jadwal{hari: "SENIN", matkul: "KALKULUS", jamaw: 14, menitaw: 30, jamak: 16, menitak: 30}
    x[2] = jadwal{hari: "SELASA", matkul: "COA", jamaw: 8, menitaw: 30, jamak: 11, menitak: 30}
    x[3] = jadwal{hari: "SELASA", matkul: "KALKULUS", jamaw: 14, menitaw: 30, jamak: 16, menitak: 30}
    x[4] = jadwal{hari: "RABU", matkul: "ALPRO", jamaw: 6, menitaw: 30, jamak: 9, menitak: 30}
    x[5] = jadwal{hari: "RABU", matkul: "PBD", jamaw: 9, menitaw: 30, jamak: 12, menitak: 3}
    x[6] = jadwal{hari: "RABU", matkul: "ETIKA", jamaw: 12, menitaw: 3, jamak: 14, menitak: 30}
    x[7] = jadwal{hari: "KAMIS", matkul: "ALPRO", jamaw: 10, menitaw: 0, jamak: 13, menitak: 0}
    x[8] = jadwal{hari: "JUMAT", matkul: "INGGRIS", jamaw: 15, menitaw: 30, jamak: 17, menitak: 30}
    *totmat = 9
}
func cekbentrok(x *jdl, totmat int, hari string, jw, mw, jk, mk int) bool {
	var mmb,msb,i,mml,msl int
	mmb=jw*60 + mw
	msb=jk*60 + mk
	for i=0;i<totmat;i++{
		if bobothari(x[i].hari)==bobothari(hari){
			mml=x[i].jamaw*60 + x[i].menitaw
			msl=x[i].jamak*60 + x[i].menitak
			if mmb<msl&&msb>mml{
				return true
			}
		}
	}
	return false
}


func inputmatkul(x *jdl, a int, hari string, totmat *int) {
    var i,jw, mw, jk, mk int
	var matkul string
	var valid bool
	valid=false
	for i = 0; i < a; i++ {
		for valid==false {
			fmt.Print("Masukkan Nama Matkul: ")
			fmt.Scan(&matkul)
			fmt.Print("Masukkan jam awal   : ")
			fmt.Scan(&jw)
			fmt.Print("Masukkan menit awal : ")
			fmt.Scan(&mw)
			fmt.Print("Masukkan jam akhir  : ")
			fmt.Scan(&jk)
			fmt.Print("Masukkan menit akhir: ")
			fmt.Scan(&mk)

			if cekbentrok(x, *totmat, hari, jw, mw, jk, mk)==true {
				fmt.Println("Jadwal bertabrakan dengan mata kuliah lain di hari yang sama!")
				fmt.Println("Silakan masukkan ulang data waktu yang berbeda")
			} else {
				valid = true 
			}
		}

		x[*totmat].hari = hari
		x[*totmat].matkul = matkul
		x[*totmat].jamaw = jw
		x[*totmat].menitaw = mw
		x[*totmat].jamak = jk
		x[*totmat].menitak = mk
		x[*totmat].tambah = true
		*totmat++
	}
    
}
func hapusdata(x *jdl, totmat *int) {
	var dicari string
	var ketemu bool
	var i,j int
	ketemu=false
	if *totmat==0{
		fmt.Println("Tidak ada data jadwal untuk dihapus.")
		return
	}
	fmt.Print("Masukkan Nama Mata Kuliah yang ingin dihapus: ")
	fmt.Scan(&dicari)
	for i=0;i<*totmat;i++{
		if x[i].matkul == dicari {
			ketemu = true
			for j = i; j < *totmat-1; j++ {
				x[j] = x[j+1]
			}
			*totmat--
			i-- 
			fmt.Printf("Jadwal mata kuliah '%s' berhasil dihapus.\n", dicari)
		}
	}
	if ketemu==false{
		fmt.Println("Mata kuliah tidak ditemukan!")
	}
}
func menucari(x *jdl, totmat int) {
		var opsi,i,count int
		var carihari,carimatkul string
		var ada bool
		fmt.Println("\n--- Fitur Pencarian Jadwal ---")
		fmt.Println("1. Cari Berdasarkan Hari")
		fmt.Println("2. Cari Berdasarkan Nama Mata Kuliah")
		fmt.Print("Pilih opsi pencarian (1-2): ")
		fmt.Scan(&opsi)
		if opsi==1{
		fmt.Print("Masukkan Hari yang dicari: ")
		fmt.Scan(&carihari)
		fmt.Println("┌────────────────────────────────────────────────────────────────────────────┐")
		fmt.Printf("                    HASIL PENCARIAN HARI: %s\n", carihari)
		fmt.Println("├────────────────────────────────────────────────────────────────────────────┤")
		fmt.Printf("  %-10s%-20s %-15s %-15s\n", "HARI", "MATAKULIAH", "JAM MASUK", "JAM KELUAR")
		fmt.Println("├──────┼──────────────────┼──────────────────┼───────────────────────────────┤")
		ada = false
		for i = 0; i < totmat; i++ {
			if bobothari(x[i].hari) == bobothari(carihari) {
				ada = true
				if count==0{
					fmt.Printf(" %-10s %-20s %02d:%02d            %02d:%02d\n",x[i].hari, x[i].matkul, x[i].jamaw, x[i].menitaw, x[i].jamak, x[i].menitak)
					count++
					
				}else{
				fmt.Printf("            %-20s %02d:%02d            %02d:%02d\n", x[i].matkul, x[i].jamaw, x[i].menitaw, x[i].jamak, x[i].menitak)
				}
			}
		}
		if ada==false{
			fmt.Println("                  Tidak ada jadwal pada hari tersebut                     ")
			}
		fmt.Println("└────────────────────────────────────────────────────────────────────────────┘")
		}else if opsi==2{
		fmt.Print("Masukkan Nama Mata Kuliah yang dicari: ")
		fmt.Scan(&carimatkul)
		fmt.Println("┌────────────────────────────────────────────────────────────────────────────┐")
		fmt.Printf("                HASIL PENCARIAN MATA KULIAH: %s\n", carimatkul)
		fmt.Println("├────────────────────────────────────────────────────────────────────────────┤")
		fmt.Printf(" %-10s %-20s %-15s %-15s\n", "HARI", "MATAKULIAH", "JAM MASUK", "JAM KELUAR")
		fmt.Println("├──────┼──────────────────┼──────────────────┼───────────────────────────────┤")
		ada = false
		for i = 0; i < totmat; i++ {
			if x[i].matkul == carimatkul {
				ada = true
				fmt.Printf(" %-10s %-20s %02d:%02d           %02d:%02d\n",
					x[i].hari, x[i].matkul, x[i].jamaw, x[i].menitaw, x[i].jamak, x[i].menitak)
			}
		}
		if ada==false{
			fmt.Println("                  Mata kuliah tidak ditemukan dalam jadwal                 ") 
		}
		fmt.Println("└────────────────────────────────────────────────────────────────────────────┘")
		}
}
			

func sortingmatkul(x *jdl, totmat int) {
    var i, j, idx,bobotj,bobotidx int
    var temp jadwal
    for i = 0; i < totmat-1; i++ {
        idx = i
        for j = i + 1; j < totmat; j++ {
            bobotj = bobothari(x[j].hari)
            bobotidx =bobothari(x[idx].hari)
            if bobotj < bobotidx {
                idx = j
            } else if bobotj == bobotidx {
                if x[j].jamaw < x[idx].jamaw {
					idx = j
				} else if x[j].jamaw == x[idx].jamaw {
					if x[j].menitaw < x[idx].menitaw {
						idx = j
					}
				}
            }
        }
        if idx != i {
            temp = x[i]
            x[i] = x[idx]
            x[idx] = temp
        }
    }
}
		
func bobothari(hari string) int {
   if hari == "SENIN" || hari == "senin" { return 1 }
	if hari == "SELASA" || hari == "selasa" { return 2 }
	if hari == "RABU" || hari == "rabu" { return 3 }
	if hari == "KAMIS" || hari == "kamis" { return 4 }
	if hari == "JUMAT" || hari == "jumat" { return 5 }
	return 6
}
func tabeldata(x *jdl, totmat int) {
	var i int
	var waktuawal,waktuakhir ,jamtext,haritext,lastHari	string
    fmt.Println("┌──────────────┬───────────────────────────┬──────────────┐")
    fmt.Printf("| %-12s | %-25s | %-12s |\n", "HARI", "MATKUL", "JAM")
    fmt.Println("├──────────────┼───────────────────────────┼──────────────┤")
    for i = 0; i < totmat; i++ {
        waktuawal = fmt.Sprintf("%02d:%02d", x[i].jamaw, x[i].menitaw)
        waktuakhir = fmt.Sprintf("-%02d:%02d", x[i].jamak, x[i].menitak)
        jamtext = waktuawal + waktuakhir

     
       
        if x[i].hari != lastHari {
          
            if i > 0 {
                fmt.Println("├──────────────┼───────────────────────────┼──────────────┤")
            }
            haritext = x[i].hari
            lastHari = x[i].hari
        } else {
           
            haritext = ""
        }

        fmt.Printf("| %-12s | %-25s | %-12s |\n", haritext, x[i].matkul, jamtext)
    }
    fmt.Println("└──────────────┴───────────────────────────┴──────────────┘")
}
func tabeldatatambahan(x *jdl, totmat int) {
	var i int
	var adat bool
	fmt.Println("─────────────────────────────────────────────────────────────────────────────")
	fmt.Println("                    TABEL JADWAL MATAKULIAH TAMBAHAN ADMIN                   ")
	fmt.Println("──────────────────────────────────────────────────────────────────────────────")
	fmt.Printf("%-10s %-20s %-15s %-15s\n", "HARI", "MATAKULIAH", "JAM MASUK", "JAM KELUAR")
	fmt.Println("────────────────────────────────────────────────────────────────────────────")
	adat = false
	for i = 0; i < totmat; i++ {
		if x[i].tambah { 
			adat = true
			fmt.Printf("%-10s %-20s %02d:%02d           %02d:%02d\n",
				x[i].hari, x[i].matkul, x[i].jamaw, x[i].menitaw, x[i].jamak, x[i].menitak)
		}
	}
	if adat==false {
		fmt.Println("                  (Tidak ada data tambahan dari admin)                      ")
	}
	fmt.Println("────────────────────────────────────────────────────────────────────────────")
}
func sortingmatkul2(x *jdl, totmat int) {
	var i,j int
	var idx jadwal
	var geser,jalan bool
	for i = 1; i < totmat; i++ {
		idx = x[i]
		j = i - 1
		jalan=true
		for j >= 0 &&jalan{
			geser = false
			if bobothari (x[j].hari) > bobothari(idx.hari) {
				geser = true
			} else if bobothari(x[j].hari) == bobothari(idx.hari) {
				if x[j].jamaw > idx.jamaw {
					geser = true
				} else if x[j].jamaw == idx.jamaw {
					if x[j].menitaw > idx.menitaw {
						geser= true
					}
				}
			}
			if geser==false {
				jalan=false
			}else{
			x[j+1] = x[j]
			j--
			}
		}
		x[j+1] =idx
	}
}
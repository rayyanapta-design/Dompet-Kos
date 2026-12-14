#Dompet Kos

program DompetKos

kamus
    type Transaksi : <
        id       : integer,
        tanggal  : string,
        jenis    : string,
        kategori : string,
        nominal  : integer
    >

    daftarTransaksi : array [1..100] of Transaksi
    temp            : array [1..100] of Transaksi
    tukar           : Transaksi
    kategoriList    : array [1..5] of string

    jumlahData, totalPemasukan, totalPengeluaran : integer
    saldo, pilihan, pilihKat, nom                : integer
    i, j, k, idxMax, subtotal                    : integer
    tgl, kat, cariKat                            : string
    batasAman, persen                            : real
    ditemukan, adaPengeluaran                    : boolean

algoritma
    jumlahData <- 0
    totalPemasukan <- 0
    totalPengeluaran <- 0

    kategoriList[1] <- "Makan"
    kategoriList[2] <- "Kopi/Jajan"
    kategoriList[3] <- "Kos/Listrik"
    kategoriList[4] <- "Kuota"
    kategoriList[5] <- "Lainnya"

    repeat
        saldo <- totalPemasukan - totalPengeluaran
        batasAman <- 0.2 * totalPemasukan

        output("========================================")
        output("   DOMPET KOS - PENCATAT KEUANGAN MABA  ")
        output("========================================")
        output("Saldo Saat Ini : Rp ", saldo)

        if totalPemasukan > 0 and saldo < batasAman then
            output("Status         : WASPADA! Saldo di bawah 20% (Mode Hemat)")
        else
            output("Status         : AMAN")
        endif

        output("----------------------------------------")
        output("1. Tambah Pemasukan")
        output("2. Catat Pengeluaran")
        output("3. Lihat Semua Riwayat Transaksi")
        output("4. Cari Transaksi (by Kategori)")
        output("5. Urutkan Pengeluaran (Termahal - Termurah)")
        output("6. Rekap Total per Kategori")
        output("0. Keluar")
        output("========================================")
        output("Pilih menu (0-6): ")
        input(pilihan)

        if pilihan == 1 then
            if jumlahData >= 100 then
                output("Error: Kapasitas penyimpanan penuh!")
            else
                output("Masukkan Tanggal (contoh: 14-12-2026): ")
                input(tgl)
                output("Sumber Pemasukan (contoh: Kiriman): ")
                input(kat)
                output("Nominal Pemasukan (Rp): ")
                input(nom)

                if nom <= 0 then
                    output("Error: Nominal harus lebih dari 0!")
                else
                    jumlahData <- jumlahData + 1
                    daftarTransaksi[jumlahData].id <- jumlahData
                    daftarTransaksi[jumlahData].tanggal <- tgl
                    daftarTransaksi[jumlahData].jenis <- "Pemasukan"
                    daftarTransaksi[jumlahData].kategori <- kat
                    daftarTransaksi[jumlahData].nominal <- nom
                    totalPemasukan <- totalPemasukan + nom
                    output("Pemasukan berhasil dicatat!")
                endif
            endif

        else if pilihan == 2 then
            if jumlahData >= 100 then
                output("Error: Kapasitas penyimpanan penuh!")
            else
                output("Pilih Kategori: 1.Makan 2.Kopi/Jajan 3.Kos/Listrik 4.Kuota 5.Lainnya")
                input(pilihKat)

                if pilihKat == 1 then
                    kat <- "Makan"
                else if pilihKat == 2 then
                    kat <- "Kopi/Jajan"
                else if pilihKat == 3 then
                    kat <- "Kos/Listrik"
                else if pilihKat == 4 then
                    kat <- "Kuota"
                else if pilihKat == 5 then
                    kat <- "Lainnya"
                else
                    kat <- "TidakValid"
                endif

                if kat == "TidakValid" then
                    output("Error: Pilihan kategori tidak valid!")
                else
                    output("Masukkan Tanggal (contoh: 14-12-2026): ")
                    input(tgl)
                    output("Nominal Pengeluaran (Rp): ")
                    input(nom)

                    if nom <= 0 then
                        output("Error: Nominal harus lebih dari 0!")
                    else if nom > saldo then
                        output("Error: Saldo tidak mencukupi!")
                    else
                        jumlahData <- jumlahData + 1
                        daftarTransaksi[jumlahData].id <- jumlahData
                        daftarTransaksi[jumlahData].tanggal <- tgl
                        daftarTransaksi[jumlahData].jenis <- "Pengeluaran"
                        daftarTransaksi[jumlahData].kategori <- kat
                        daftarTransaksi[jumlahData].nominal <- nom
                        totalPengeluaran <- totalPengeluaran + nom
                        output("Pengeluaran berhasil dicatat!")
                    endif
                endif
            endif

        else if pilihan == 3 then
            if jumlahData == 0 then
                output("Belum ada data transaksi yang tersimpan.")
            else
                for i <- 1 to jumlahData do
                    output(daftarTransaksi[i].id, daftarTransaksi[i].tanggal, daftarTransaksi[i].jenis, daftarTransaksi[i].kategori, daftarTransaksi[i].nominal)
                endfor
            endif

        else if pilihan == 4 then
            if jumlahData == 0 then
                output("Belum ada data transaksi yang tersimpan.")
            else
                output("Pilih Kategori dicari: 1.Makan 2.Kopi/Jajan 3.Kos/Listrik 4.Kuota 5.Lainnya")
                input(pilihKat)

                if pilihKat == 1 then
                    cariKat <- "Makan"
                else if pilihKat == 2 then
                    cariKat <- "Kopi/Jajan"
                else if pilihKat == 3 then
                    cariKat <- "Kos/Listrik"
                else if pilihKat == 4 then
                    cariKat <- "Kuota"
                else
                    cariKat <- "Lainnya"
                endif

                ditemukan <- false
                for i <- 1 to jumlahData do
                    if daftarTransaksi[i].kategori == cariKat then
                        output(daftarTransaksi[i].tanggal, daftarTransaksi[i].jenis, daftarTransaksi[i].kategori, daftarTransaksi[i].nominal)
                        ditemukan <- true
                    endif
                endfor

                if not ditemukan then
                    output("Data dengan kategori tersebut tidak ditemukan.")
                endif
            endif

        else if pilihan == 5 then
            if jumlahData == 0 then
                output("Belum ada data transaksi yang tersimpan.")
            else
                for i <- 1 to jumlahData do
                    temp[i] <- daftarTransaksi[i]
                endfor

                for i <- 1 to jumlahData - 1 do
                    idxMax <- i
                    for j <- i + 1 to jumlahData do
                        if temp[j].nominal > temp[idxMax].nominal then
                            idxMax <- j
                        endif
                    endfor
                    tukar <- temp[i]
                    temp[i] <- temp[idxMax]
                    temp[idxMax] <- tukar
                endfor

                adaPengeluaran <- false
                for i <- 1 to jumlahData do
                    if temp[i].jenis == "Pengeluaran" then
                        output(temp[i].nominal, temp[i].kategori, temp[i].tanggal)
                        adaPengeluaran <- true
                    endif
                endfor

                if not adaPengeluaran then
                    output("Belum ada catatan pengeluaran.")
                endif
            endif

        else if pilihan == 6 then
            if jumlahData == 0 or totalPengeluaran == 0 then
                output("Belum ada data pengeluaran untuk direkap.")
            else
                for k <- 1 to 5 do
                    subtotal <- 0
                    for i <- 1 to jumlahData do
                        if daftarTransaksi[i].jenis == "Pengeluaran" and daftarTransaksi[i].kategori == kategoriList[k] then
                            subtotal <- subtotal + daftarTransaksi[i].nominal
                        endif
                    endfor
                    persen <- (subtotal / totalPengeluaran) * 100
                    output(kategoriList[k], subtotal, persen)
                endfor
            endif

        else if pilihan != 0 then
            output("Pilihan menu tidak valid!")
        endif

    until pilihan == 0

    output("Terima kasih telah menggunakan Dompet Kos!")
endprogram

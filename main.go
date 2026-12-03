package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

var in = bufio.NewReader(os.Stdin)

func baca(p string) string {
	fmt.Print(p)
	s, _ := in.ReadString('\n')
	return strings.TrimSpace(s)
}

func angka(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

// membaca file CSV tanpa baris header
func muat(file string) [][]string {
	f, err := os.Open(file)
	if err != nil {
		fmt.Println("Gagal membuka", file)
		return nil
	}
	defer f.Close()
	rows, _ := csv.NewReader(f).ReadAll()
	if len(rows) > 0 {
		rows = rows[1:]
	}
	return rows
}

// menambah satu baris di akhir file CSV
func tambah(file string, row []string) {
	f, err := os.OpenFile(file, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Gagal menyimpan", file)
		return
	}
	defer f.Close()
	w := csv.NewWriter(f)
	w.Write(row)
	w.Flush()
}

// stok sekarang = stok awal - total qty terjual
func stok(prod, trx [][]string) map[string]int {
	m := map[string]int{}
	for _, p := range prod {
		m[p[0]] = int(angka(p[4]))
	}
	for _, t := range trx {
		m[t[3]] -= int(angka(t[6]))
	}
	return m
}

func daftar(prod [][]string, st map[string]int) {
	fmt.Printf("\n%-4s %-8s %-22s %10s %6s\n", "No", "ID", "Nama Menu", "Harga", "Stok")
	for i, p := range prod {
		fmt.Printf("%-4d %-8s %-22s %10s %6d\n", i+1, p[0], p[1], p[3], st[p[0]])
	}
}

func tambahProduk() {
	id := fmt.Sprintf("MNU%03d", len(muat("produk.csv"))+1)
	row := []string{id, baca("Nama menu : "), baca("Kategori  : "), baca("Harga     : "), baca("Stok awal : ")}
	tambah("produk.csv", row)
	fmt.Println("Produk", id, "tersimpan.")
}

func jual() {
	prod, trx := muat("produk.csv"), muat("transaksi_dummy.csv")
	st := stok(prod, trx)
	daftar(prod, st)
	no, _ := strconv.Atoi(baca("\nPilih produk [nomor] : "))
	qty, _ := strconv.Atoi(baca("Jumlah beli         : "))
	if no < 1 || no > len(prod) || qty < 1 {
		fmt.Println("Input tidak valid.")
		return
	}
	p := prod[no-1]
	if st[p[0]] <= 0 {
		fmt.Println("Stok habis.")
		return
	}
	if st[p[0]] < qty {
		fmt.Println("Stok kurang, jumlah beli disesuaikan menjadi 1.")
		qty = 1
	}
	sub := float64(qty) * angka(p[3])
	disc := 0.0
	if qty >= 5 {
		disc = sub * 0.05
	}
	ppn := (sub - disc) * 0.11
	id := fmt.Sprintf("TRX%04d", len(trx)+1)
	fmt.Printf("\n%s | %s x%d\n", id, p[1], qty)
	fmt.Printf("Subtotal : Rp %.2f\nDiskon 5%%: Rp %.2f\nPPN 11%%  : Rp %.2f\nTotal    : Rp %.2f\n", sub, disc, ppn, sub-disc+ppn)
	tambah("transaksi_dummy.csv", []string{id, time.Now().Format("2006-01-02"), "Kasir01", p[0], p[1], p[3], strconv.Itoa(qty)})
}

// menjalankan program C atau COBOL dan menampilkan hasilnya
func jalankan(program string) {
	cmd := exec.Command(program)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Println("Gagal menjalankan", program, ":", err)
	}
}

func main() {
	for {
		fmt.Println("\n=== SISTEM POINT OF SALES - WARUNG MIE AYAM ===")
		fmt.Println("[1] Lihat Produk\n[2] Tambah Produk\n[3] Transaksi Penjualan")
		fmt.Println("[4] Proses Data (C)\n[5] Laporan Pendapatan (COBOL)\n[0] Keluar")
		switch baca("Pilih menu: ") {
		case "1":
			prod := muat("produk.csv")
			daftar(prod, stok(prod, muat("transaksi_dummy.csv")))
		case "2":
			tambahProduk()
		case "3":
			jual()
		case "4":
			jalankan("./olah_data")
		case "5":
			jalankan("./laporan")
		case "0":
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

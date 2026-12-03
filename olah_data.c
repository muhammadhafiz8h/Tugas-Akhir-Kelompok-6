#include <stdio.h>
#include <stdlib.h>
#include <math.h>

/* Satu record penjualan. Uang disimpan dalam sen agar tidak ada selisih pembulatan. */
typedef struct {
    char trx[8], prd[8], nama[32];
    int qty;
    long long sub, disc, ppn, net;
} Rec;

int main(void) {
    FILE *in = fopen("transaksi_dummy.csv", "r");
    if (!in) {
        printf("Gagal membuka transaksi_dummy.csv\n");
        return 1;
    }

    size_t cap = 10, n = 0;                      /* kapasitas awal 10 record */
    Rec *r = malloc(cap * sizeof(Rec));
    if (!r) { fclose(in); return 1; }

    long long tk = 0, td = 0, tp = 0, tb = 0;
    char line[256];
    fgets(line, sizeof line, in);                /* lewati baris header */

    while (fgets(line, sizeof line, in)) {
        char tgl[16], kasir[16];
        long harga;
        Rec x;
        if (sscanf(line, "%7[^,],%15[^,],%15[^,],%7[^,],%31[^,],%ld,%d",
                   x.trx, tgl, kasir, x.prd, x.nama, &harga, &x.qty) != 7)
            continue;

        if (n == cap) {                          /* penuh: kapasitas digandakan */
            cap *= 2;
            Rec *t = realloc(r, cap * sizeof(Rec));
            if (!t) { free(r); fclose(in); return 1; }
            r = t;
        }

        x.sub  = (long long)harga * x.qty * 100;
        x.disc = (x.qty >= 5) ? x.sub * 5 / 100 : 0;
        x.ppn  = llround((x.sub - x.disc) * 0.11);
        x.net  = x.sub - x.disc + x.ppn;
        r[n++] = x;
        tk += x.sub; td += x.disc; tp += x.ppn; tb += x.net;
    }
    fclose(in);

    /* Tulis file lebar tetap (79 karakter per baris) untuk dibaca COBOL */
    FILE *out = fopen("processed_sales.dat", "w");
    if (!out) { free(r); return 1; }
    for (size_t i = 0; i < n; i++)
        fprintf(out, "%-7s%-6s%-20.20s%02d%011lld%011lld%011lld%011lld\n",
                r[i].trx, r[i].prd, r[i].nama, r[i].qty,
                r[i].sub, r[i].disc, r[i].ppn, r[i].net);
    fclose(out);

    printf("=== RINGKASAN OLAH DATA PENJUALAN (C) ===\n");
    printf("Jumlah Record Diproses : %zu\n", n);
    printf("Penjualan Kotor        : Rp %.2f\n", tk / 100.0);
    printf("Total Diskon (5%%)      : Rp %.2f\n", td / 100.0);
    printf("Total PPN (11%%)        : Rp %.2f\n", tp / 100.0);
    printf("Pendapatan Bersih      : Rp %.2f\n", tb / 100.0);
    printf("File keluaran          : processed_sales.dat\n");

    free(r);
    return 0;
}

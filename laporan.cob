       IDENTIFICATION DIVISION.
       PROGRAM-ID. LAPORAN.
       ENVIRONMENT DIVISION.
       INPUT-OUTPUT SECTION.
       FILE-CONTROL.
           SELECT F-JUAL ASSIGN TO "processed_sales.dat"
               ORGANIZATION IS LINE SEQUENTIAL.
       DATA DIVISION.
       FILE SECTION.
       FD F-JUAL.
       01 REC-JUAL.
          05 ID-JUAL    PIC X(7).
          05 REF-PRD    PIC X(6).
          05 REF-NAMA   PIC X(20).
          05 QTY-JUAL   PIC 99.
          05 SUB-JUAL   PIC 9(9)V99.
          05 DISC-JUAL  PIC 9(9)V99.
          05 PPN-JUAL   PIC 9(9)V99.
          05 NET-JUAL   PIC 9(9)V99.
       WORKING-STORAGE SECTION.
       01 AKHIR      PIC X VALUE "N".
       01 JML-TRX    PIC 9(5) VALUE 0.
       01 TOT-KOTOR  PIC 9(12)V99 VALUE 0.
       01 TOT-DISKON PIC 9(12)V99 VALUE 0.
       01 TOT-PPN    PIC 9(12)V99 VALUE 0.
       01 TOT-BERSIH PIC 9(12)V99 VALUE 0.
       01 TAMPIL-RP  PIC ZZZ,ZZZ,ZZZ,ZZ9.99.
       01 TAMPIL-N   PIC ZZ,ZZ9.
       PROCEDURE DIVISION.
       UTAMA.
           OPEN INPUT F-JUAL
           PERFORM UNTIL AKHIR = "Y"
               READ F-JUAL
                   AT END
                       MOVE "Y" TO AKHIR
                   NOT AT END
                       ADD 1 TO JML-TRX
                       ADD SUB-JUAL TO TOT-KOTOR
                       ADD DISC-JUAL TO TOT-DISKON
                       ADD PPN-JUAL TO TOT-PPN
                       ADD NET-JUAL TO TOT-BERSIH
               END-READ
           END-PERFORM
           CLOSE F-JUAL
           DISPLAY "=== LAPORAN PENDAPATAN POS (PRODUK & PENJUALAN) ==="
           MOVE JML-TRX TO TAMPIL-N
           DISPLAY "Total Record Penjualan : " FUNCTION TRIM(TAMPIL-N)
           MOVE TOT-KOTOR TO TAMPIL-RP
           DISPLAY "Penjualan Kotor        : Rp "
                   FUNCTION TRIM(TAMPIL-RP)
           MOVE TOT-DISKON TO TAMPIL-RP
           DISPLAY "Total Diskon (5%)      : Rp "
                   FUNCTION TRIM(TAMPIL-RP)
           MOVE TOT-PPN TO TAMPIL-RP
           DISPLAY "Total PPN (11%)        : Rp "
                   FUNCTION TRIM(TAMPIL-RP)
           MOVE TOT-BERSIH TO TAMPIL-RP
           DISPLAY "Pendapatan Bersih      : Rp "
                   FUNCTION TRIM(TAMPIL-RP)
           STOP RUN.

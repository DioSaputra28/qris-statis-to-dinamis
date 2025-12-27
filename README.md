# QRIS Statis ke Dinamis

Library Go untuk mengkonversi QRIS statis menjadi QRIS dinamis dengan menambahkan jumlah transaksi.

## Deskripsi

QRIS (Quick Response Code Indonesian Standard) adalah standar kode QR untuk pembayaran digital di Indonesia. QRIS statis memiliki jumlah transaksi yang固定 (tetap), sedangkan QRIS dinamis memungkinkan jumlah transaksi yang spesifik untuk setiap transaksi.

Library ini memudahkan konversi dari QRIS statis ke QRIS dinamis dengan menambahkan tag 54 (Transaction Amount) dan menghitung ulang CRC-16 CCITT untuk validasi data.

## Instalasi

```bash
go get github.com/DioSaputra28/qris-statis-to-dinamis
```

## Penggunaan

### Contoh Dasar

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/DioSaputra28/qris-statis-to-dinamis/parser"
)

func main() {
    // Membuat instance parser baru
    p := parser.New()
    
    // QRIS statis contoh
    staticQRIS := "00020101021126UROID123456789"
    
    // Jumlah transaksi dalam rupiah (string)
    amount := "50000" // Rp 50,000
    
    // Konversi ke QRIS dinamis
    err := p.ParseQris(staticQRIS, amount)
    if err != nil {
        log.Fatal("Error parsing QRIS:", err)
    }
    
    // Mengambil hasil QRIS dinamis
    dynamicQRIS := p.QRIS
    fmt.Println("QRIS Dinamis:", dynamicQRIS)
}
```

### Contoh dengan Error Handling

```go
func convertQRISExample() {
    p := parser.New()
    
    // QRIS statis (contoh)
    staticQRIS := "00020101021126UROID123456789"
    amount := "100000" // Rp 100,000
    
    err := p.ParseQris(staticQRIS, amount)
    if err != nil {
        if strings.Contains(err.Error(), "tag 63 not found") {
            fmt.Println("Error: QRIS tidak valid - tag 63 tidak ditemukan")
        } else {
            fmt.Println("Error:", err.Error())
        }
        return
    }
    
    fmt.Println("Konversi berhasil!")
    fmt.Println("QRIS Dinamis:", p.QRIS)
}
```

## Cara Kerja

Library ini melakukan langkah-langkah berikut:

1. **Parsing QRIS**: Menganalisis struktur QRIS untuk mengidentifikasi tag-tag yang ada
2. **Penghapusan Tag 54**: Menghapus tag 54 (Transaction Amount) yang sudah ada dari QRIS statis
3. **Penambahan Tag 54 Baru**: Menyisipkan tag 54 baru dengan jumlah transaksi sebelum tag 63 (CRC)
4. **Perhitungan CRC**: Menghitung ulang CRC-16 CCITT untuk memastikan integritas data
5. **Generasi QRIS Dinamis**: Menghasilkan QRIS dinamis yang siap untuk pembayaran

### Struktur Tag QRIS

- **Tag 54**: Transaction Amount (jumlah transaksi)
- **Tag 63**: CRC (Cyclic Redundancy Check) untuk validasi data

## API Reference

### Parser

Struct utama untuk melakukan konversi QRIS.

```go
type Parser struct {
    QRIS string  // Hasil QRIS dinamis setelah konversi
}
```

### New()

Membuat instance Parser baru.

```go
func New() *Parser
```

### ParseQris(qris, amount)

Mengkonversi QRIS statis ke QRIS dinamis.

**Parameter:**
- `qris` (string): QRIS statis yang akan dikonversi
- `amount` (string): Jumlah transaksi dalam format string (contoh: "10000", "50000")

**Returns:**
- `error`: nil jika berhasil, error jika terjadi kesalahan

**Contoh Error:**
- QRIS tidak valid
- Tag 63 tidak ditemukan
- Format amount tidak valid

## Persyaratan

- Go 1.25.4 atau lebih baru

## Lisensi

MIT License - lihat file LICENSE untuk detail lengkap.

## Kontribusi

Kontribusi sangat diterima! Silakan buat pull request atau issue untuk improvement.

## Keterbatasan

- Library ini hanya mendukung konversi dari QRIS statis ke dinamis
- Tidak mendukung parsing QRIS dari gambar atau file
- Hanya mendukung QRIS format Indonesia
- Amount harus dalam format string tanpa desimal (sen)

## Changelog

### v1.0.0
- Initial release
- Konversi QRIS statis ke dinamis
- Implementasi CRC-16 CCITT
- Parsing dan manipulasi tag QRIS
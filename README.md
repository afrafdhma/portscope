# portscope

Pemeriksa port TCP konkuren untuk host milik sendiri (default `127.0.0.1`) menggunakan Go standar tanpa dependensi eksternal.

## Fitur
- Memeriksa rentang port (misal `20-1024` atau `22,80,443,8000-8010`) secara **konkuren** dengan worker pool.
- Mendukung konfigurasi **timeout** per port.
- Output **tabel** rapi lengkap dengan status, tebakan layanan umum, dan latensi (`ms`).
- Filter `--open-only` dan output opsional `--json`.

## Cara Instal
Pastikan Go 1.21+ sudah terpasang.

```bash
cd 02-portscope
go build -o portscope .
```

## Contoh Pakai
Memeriksa port umum di localhost:
```bash
./portscope -host 127.0.0.1 -ports 22,80,443,8000-8010 -timeout 200
```

Hanya tampilkan port yang terbuka:
```bash
./portscope -ports 1-1024 -open-only
```

Output JSON:
```bash
./portscope -ports 80,443 -json
```

Menjalankan unit test:
```bash
go test -v ./...
```

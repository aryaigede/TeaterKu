# Uji Film dengan Postman

Koleksi ini menguji endpoint film dari awal sampai akhir, termasuk kasus gagal.

| File | Isi |
| --- | --- |
| `teaterku-movie.postman_collection.json` | 38 request beserta pemeriksaannya |
| `teaterku-local.postman_environment.json` | Alamat server (`baseUrl`), genre yang dipakai (`genreId`), dan akun admin (`adminEmail`, `adminPassword`) |
| `teaterku-kerangka.postman_collection.json` | Route fitur yang masih kerangka; semuanya harus menjawab 501 |

## Persiapan

1. Isi `SEED_ADMIN_EMAIL` dan `SEED_ADMIN_PASSWORD` di `.env`, jalankan MongoDB, isi data awal, lalu nyalakan server dari root repo:

   ```bash
   go run . -role=seed
   go run .
   ```

2. Ambil id salah satu genre. Id ini berbeda di setiap database.

   ```bash
   mongosh teaterku --eval "db.genres.find({}, { name: 1 })"
   ```

   Tanpa `mongosh`, buka koleksi `genres` di MongoDB Compass dan salin `_id`-nya.

## Lewat Postman

1. Import kedua file JSON di atas.
2. Pilih environment **TeaterKu Local**, lalu isi `genreId` dengan id tadi (24 karakter, tanpa `ObjectId(...)`). Isi juga `adminEmail` dan `adminPassword` sesuai `SEED_ADMIN_*` di `.env`.
3. Jalankan seluruh koleksi dengan Collection Runner, sesuai urutan.

## Lewat terminal

Butuh Node.js. Jalankan dari root repo:

```bash
npx newman run docs/postman/teaterku-movie.postman_collection.json -e docs/postman/teaterku-local.postman_environment.json --env-var "genreId=ISI_ID_GENRE" --env-var "adminEmail=ISI_EMAIL" --env-var "adminPassword=ISI_PASSWORD"
```

Hasil yang benar: kolom `failed` bernilai 0 di semua baris.

## Catatan

- Jangan menjalankannya bersamaan dengan orang lain yang menambah film di database yang sama, karena pemeriksaan pagination memakai dua film terbaru.
- Login dibatasi 5 kali per menit. Kalau request 00 menjawab 429, tunggu satu menit.
- Film uji dihapus di akhir. Karena memakai soft delete, dokumennya tetap ada di MongoDB tetapi tidak muncul di API.
- Sebelum meng-export ulang environment, kosongkan `genreId`, `adminEmail`, dan `adminPassword`, lalu pastikan tidak ada variabel lain selain itu dan `baseUrl`.

## Koleksi kerangka

`teaterku-kerangka.postman_collection.json` memastikan route fitur yang belum dibuat sudah terdaftar dan menjawab `501 NOT_IMPLEMENTED`, bukan 404. Saat ini berisi studio, jadwal tayang (T32a), dan reservasi (T33a). Koleksi ini tidak butuh `genreId` maupun data di database.

```bash
npx newman run docs/postman/teaterku-kerangka.postman_collection.json -e docs/postman/teaterku-local.postman_environment.json
```

Ketika fitur selesai dibuat, pindahkan request-nya ke koleksi fitur tersebut dan ubah status yang diharapkan.

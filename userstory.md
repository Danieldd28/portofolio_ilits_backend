### **1. Model Data: `Buku`**

Pertama, kita definisikan struktur data (model) yang akan disimpan di database.

```json
{
  "id": "string", 
  "judul": "string",
  "penulis": "string",
  "penerbit": "string",
  "tahun_terbit": "integer",
  "jumlah_stok": "integer",
  "created_at": "timestamp", 
  "updated_at": "timestamp"  
}
```

-----

### **2. API Endpoints (Rute)**

Ini adalah "alamat-alamat" yang akan diekspos oleh backend Anda untuk dimanfaatkan oleh *client* (frontend/aplikasi lain).

#### **CREATE: Menambahkan Buku Baru**

  * **Endpoint**: `POST /api/books`
  * **Fungsi**: Menerima data buku baru dari *client*, memvalidasinya, dan menyimpannya ke database.
  * **Request Body (Payload)**: *Client* harus mengirimkan data dalam format JSON.
    ```json
    {
      "judul": "Cantik Itu Luka",
      "penulis": "Eka Kurniawan",
      "penerbit": "Gramedia Pustaka Utama",
      "tahun_terbit": 2002,
      "jumlah_stok": 10
    }
    ```
  * **Logika Backend**:
    1.  Menerima *request*.
    2.  **Validasi**: Pastikan `judul`, `penulis`, `penerbit` tidak kosong. Pastikan `tahun_terbit` dan `jumlah_stok` adalah angka.
    3.  Jika validasi gagal, kirim respons error `400 Bad Request` dengan pesan yang jelas.
    4.  Jika sukses, simpan data ke database dan hasilkan `id` unik.
  * **Respons Sukses (Kode: `201 Created`)**:
    ```json
    {
      "id": "a1b2c3d4-e5f6-7890-1234-567890abcdef",
      "judul": "Cantik Itu Luka",
      "penulis": "Eka Kurniawan",
      "penerbit": "Gramedia Pustaka Utama",
      "tahun_terbit": 2002,
      "jumlah_stok": 10,
      "created_at": "2025-10-05T18:30:00Z",
      "updated_at": "2025-10-05T18:30:00Z"
    }
    ```

-----

#### **READ: Mendapatkan Data Buku**

Ada dua skenario untuk membaca data:

**A. Mendapatkan Semua Buku (dan Pencarian)**

  * **Endpoint**: `GET /api/books`
  * **Fungsi**: Mengambil semua data buku dari database. Endpoint ini juga bisa menangani *query parameter* untuk pencarian. Contoh: `GET /api/books?search=Laskar`
  * **Logika Backend**:
    1.  Jika ada *query parameter* `?search=`, lakukan query ke database yang memfilter `judul` atau `penulis` berdasarkan kata kunci tersebut.
    2.  Jika tidak ada, ambil semua data buku.
  * **Respons Sukses (Kode: `200 OK`)**: Mengembalikan sebuah *array* berisi objek buku.
    ```json
    [
      { "id": "uuid-1", "judul": "Laskar Pelangi", "penulis": "Andrea Hirata", "jumlah_stok": 5 },
      { "id": "uuid-2", "judul": "Bumi Manusia", "penulis": "Pramoedya Ananta Toer", "jumlah_stok": 3 }
    ]
    ```

**B. Mendapatkan Satu Buku Spesifik**

  * **Endpoint**: `GET /api/books/{id}` (contoh: `/api/books/uuid-1`)
  * **Fungsi**: Mengambil data satu buku berdasarkan ID-nya.
  * **Logika Backend**:
    1.  Ambil `{id}` dari URL.
    2.  Cari buku di database dengan ID tersebut.
    3.  Jika tidak ditemukan, kirim respons error `404 Not Found`.
  * **Respons Sukses (Kode: `200 OK`)**: Mengembalikan satu objek buku.
    ```json
    { "id": "uuid-1", "judul": "Laskar Pelangi", "penulis": "Andrea Hirata", ... }
    ```

-----

#### **UPDATE: Memperbarui Data Buku**

  * **Endpoint**: `PUT /api/books/{id}` (contoh: `/api/books/uuid-1`)
  * **Fungsi**: Menerima data baru dari *client* untuk memperbarui buku yang sudah ada berdasarkan ID.
  * **Request Body (Payload)**: Mirip seperti `POST`, berisi data lengkap yang ingin diubah.
    ```json
    {
      "judul": "Laskar Pelangi",
      "penulis": "Andrea Hirata",
      "penerbit": "Bentang Pustaka",
      "tahun_terbit": 2005,
      "jumlah_stok": 7 
    }
    ```
  * **Logika Backend**:
    1.  Ambil `{id}` dari URL dan data dari *request body*.
    2.  Cari buku berdasarkan ID. Jika tidak ada, kirim error `404 Not Found`.
    3.  Lakukan validasi data baru (sama seperti `POST`). Jika gagal, kirim error `400 Bad Request`.
    4.  Jika semua valid, perbarui data buku di database.
  * **Respons Sukses (Kode: `200 OK`)**: Mengembalikan objek buku yang sudah diperbarui.
    ```json
    { "id": "uuid-1", "judul": "Laskar Pelangi", ..., "jumlah_stok": 7, ... }
    ```

-----

#### **DELETE: Menghapus Buku**

  * **Endpoint**: `DELETE /api/books/{id}` (contoh: `/api/books/uuid-1`)
  * **Fungsi**: Menghapus data buku dari database berdasarkan ID.
  * **Logika Backend**:
    1.  Ambil `{id}` dari URL.
    2.  Cari buku berdasarkan ID. Jika tidak ada, kirim error `404 Not Found`.
    3.  Jika ada, hapus record buku tersebut dari database.
  * **Respons Sukses (Kode: `200 OK` atau `204 No Content`)**:
      * Bisa mengembalikan pesan konfirmasi:
        ```json
        {
          "message": "Buku dengan ID uuid-1 berhasil dihapus."
        }
        ```
      * Atau hanya mengembalikan status `204 No Content` tanpa *body* sama sekali, yang juga merupakan praktik umum.
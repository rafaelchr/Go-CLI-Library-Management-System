# 📚 Simple Go CLI Library Management System

Aplikasi manajemen perpustakaan berbasis Command Line Interface (CLI) yang dibangun menggunakan bahasa pemrograman Go (Golang). Sistem ini memungkinkan pengguna untuk mendaftar sebagai **Librarian (Pustakawan)** atau **Student (Pelajar/Mahasiswa)**, melakukan login, dan menjalankan operasi dasar perpustakaan seperti menambah buku, melihat daftar buku, meminjam, dan mengembalikan buku.

---

## 🚀 Fitur Utama

### Menu Umum (Pre-Login)
* **Daftar Akun:** Membuat akun baru sebagai Librarian atau Student.
* **Login Akun:** Masuk sebagai Librarian atau Student.
* **List Anggota:** Melihat daftar Librarian dan Student yang terdaftar.

### Menu Librarian
* **Daftar Buku:** Melihat semua buku di perpustakaan, termasuk status ketersediaan.
* **Daftar Pinjaman:** Melihat daftar buku yang sedang dipinjam oleh setiap Student.
* **Tambah Buku:** Menambahkan buku baru ke koleksi.
* **Edit Buku:** Mengubah detail buku yang sudah ada.
* **Hapus Buku:** Menghapus buku (hanya jika buku tersebut tidak sedang dipinjam).
* **Logout:** Keluar dari sesi Librarian.

### Menu Student
* **Pinjam Buku:** Meminjam buku yang tersedia.
* **Kembalikan Buku:** Mengembalikan buku yang telah dipinjam.
* **Daftar Buku:** Melihat daftar semua buku dan status ketersediaannya.
* **Daftar Pinjaman (Me):** Melihat daftar buku yang sedang dipinjam oleh akun Student yang sedang login.
* **Logout:** Keluar dari sesi Student.

---

## 🛠️ Teknologi yang Digunakan

* **Bahasa Pemrograman:** Go (Golang)
* **Tipe Aplikasi:** Console/CLI Application
* **Struktur Data:** Menggunakan `slice` untuk menyimpan data anggota (`Librarian`, `Student`, `Book`) dan `map` (`map[int][]entity.Book`) untuk melacak buku yang dipinjam, di mana `int` adalah ID Student.

---

## ⚙️ Instalasi dan Setup

Aplikasi ini memerlukan **Go (Golang)** versi terbaru yang terinstal di sistem Anda.

1.  **Clone Repositori:**
    ```bash
    git clone [URL_REPOSITORI_ANDA]
    cd [NAMA_FOLDER_REPOSITORI]
    ```

2.  **Struktur Proyek (Asumsi):**
    Pastikan struktur proyek Anda terlihat seperti ini (berdasarkan impor kode):
    ```
    .
    ├── main.go
    └── library/
        └── init/
            └── entity/
                └── (file entity.go yang mendefinisikan struct seperti Book, Library, Student, dll.)
    ```

3.  **Jalankan Aplikasi:**
    Gunakan perintah `go run` dari direktori utama (`main.go`):
    ```bash
    go run main.go
    ```
    Atau, Anda dapat membangun *executable* terlebih dahulu:
    ```bash
    go build
    ```
    ```bash
    ./[NAMA_FILE_EXECUTABLE]
    ```

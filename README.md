# Study Case: Sistem Perpustakaan

## Deskripsi

Kamu diminta membuat sistem perpustakaan sederhana menggunakan Go. Sistem ini memiliki dua role: Librarian dan Student, dengan fungsi-fungsi yang berbeda. Sistem harus menggunakan struct, method, slice, dan pointer receiver.

### Role dan Fungsi
- #### Librarian
  - Bisa menambahkan buku baru ke perpustakaan.
  - Bisa menghapus buku dari perpustakaan.
  - Bisa melihat daftar semua buku.
  - Bisa melihat daftar peminjaman buku oleh student.

- #### Student
  - Bisa mendaftar akun.
  - Bisa meminjam buku.
  - Bisa mengembalikan buku.
  - Bisa melihat daftar buku yang dipinjam sendiri.

### Entitas Utama

- #### Book

  - Attributes: ID, Title, Author, Available (bool)
  - User (bisa diimplementasikan dengan Student dan Librarian struct)
  - Attributes: ID, Name, Role ("librarian" / "student")

- #### Library

  - Menyimpan slice buku ([]Book)
  - Menyimpan slice peminjaman (map[Student][]Book)

### Simulasi interaksi:

- Librarian menambahkan beberapa buku
- Student mendaftar dan meminjam buku
- Student mengembalikan buku
- Librarian melihat daftar peminjaman

### Catatan

- Tidak perlu membuat UI, cukup simulasi di main() dengan fmt.Println.
- Fokus pada struct, slice, pointer receiver, method, dan interface.
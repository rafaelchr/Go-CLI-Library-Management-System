package main

import (
	"bufio"
	"fmt"
	"library/init/entity"
	"os"
	"strconv"
	"strings"
)

var CurrentUser entity.SessionUser

var Library = entity.Library{
	Borrowed: make(map[int][]entity.Book),
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	var decision int

	for decision != 5 {
		fmt.Print("Pilih aksi:\n1. Daftar Akun\n2. Login Akun Librarian\n3. Login Akun Student\n4. List Anggota\n5. Exit\nPilihan: ")
		decisionStr, _ := reader.ReadString('\n')
		decisionStr = strings.TrimSpace(decisionStr)
		decision, _ = strconv.Atoi(decisionStr)

		switch decision {
		case 1:
			fmt.Print("Name: ")
			name, _ := reader.ReadString('\n')
			name = strings.TrimSpace(name)

			fmt.Print("Role (1. Librarian, 2. Student): ")
			roleStr, _ := reader.ReadString('\n')
			roleStr = strings.TrimSpace(roleStr)
			role, _ := strconv.Atoi(roleStr)

			fmt.Print("Password: ")
			password, _ := reader.ReadString('\n')
			password = strings.TrimSpace(password)

			switch role {
			case 1:
				user := entity.Librarian{
					ID:       len(Library.Librarian) + 1,
					Name:     name,
					Role:     entity.LibrarianRole,
					Password: password,
				}
				Library.Librarian = append(Library.Librarian, user)
				fmt.Printf("Akun Librarian %s dengan ID %d berhasil dibuat.\n", user.Name, user.ID)
			case 2:
				user := entity.Student{
					ID:       len(Library.Student) + 1,
					Name:     name,
					Role:     entity.StudentRole,
					Password: password,
				}
				Library.Student = append(Library.Student, user)
				fmt.Printf("Akun Student %s dengan ID %d berhasil dibuat.\n", user.Name, user.ID)
			}
		case 2:
			fmt.Print("Nama: ")
			name, _ := reader.ReadString('\n')
			name = strings.TrimSpace(name)

			fmt.Print("Password: ")
			password, _ := reader.ReadString('\n')
			password = strings.TrimSpace(password)

			handleLoginLibrarian(name, password)
		case 3:
			fmt.Print("Nama: ")
			name, _ := reader.ReadString('\n')
			name = strings.TrimSpace(name)

			fmt.Print("Password: ")
			password, _ := reader.ReadString('\n')
			password = strings.TrimSpace(password)

			handleLoginStudent(name, password)
		case 4:
			allMember()
		}
	}
}

func handleLoginLibrarian(name string, password string) {
	for _, lib := range Library.Librarian {
		if lib.Name == name && lib.Password == password {
			CurrentUser.ID = lib.ID
			CurrentUser.Name = lib.Name
			CurrentUser.Role = lib.Role
			fmt.Printf("Berhasil login! Selamat datang librarian %s. \n", CurrentUser.Name)

			librarianActivity()
			return
		}
	}
	fmt.Println("Login gagal. Kombinasi Nama dan Password Librarian salah.")
}

func handleLoginStudent(name string, password string) {
	for _, stu := range Library.Student {
		if stu.Name == name && stu.Password == password {
			CurrentUser.ID = stu.ID
			CurrentUser.Name = stu.Name
			CurrentUser.Role = stu.Role
			fmt.Printf("Berhasil login! Selamat datang student %s. \n", CurrentUser.Name)

			studentActivity()
			return
		}
	}

	fmt.Println("Login gagal. Kombinasi Nama dan Password Student salah.")
}

func allMember() {
	fmt.Println("Librarian")
	if len(Library.Librarian) < 1 {
		fmt.Println("Belum ada librarian")
	} else {
		for _, lib := range Library.Librarian {
			fmt.Println("-", lib.Name)
		}
	}

	fmt.Println("Student")
	if len(Library.Student) < 1 {
		fmt.Println("Belum ada student")
	} else {
		for _, stu := range Library.Student {
			fmt.Println("-", stu.Name)
		}
	}
}

func librarianActivity() {
	reader := bufio.NewReader(os.Stdin)

mainLoop:
	for {
		fmt.Print("1. Daftar Buku\n2. Daftar Pinjaman\n3. Tambah Buku\n4. Edit Buku \n5. Hapus Buku\n6. Logout\nPilihan: ")
		actStr, _ := reader.ReadString('\n')
		actStr = strings.TrimSpace(actStr)
		act, _ := strconv.Atoi(actStr)

		switch act {
		case 1:

			fmt.Println("Daftar Buku, Available (A) Borrowed (B)")

			if len(Library.Book) < 1 {
				fmt.Println("Belum ada buku")
			} else {
				for _, book := range Library.Book {
					isAvailable := "(A)"
					if !book.Available {
						isAvailable = "(B)"
					}
					fmt.Printf("%s | ID: %d | Judul: %s | Penulis: %s\n", isAvailable, book.ID, book.Title, book.Author)
				}
			}
		case 2:

			fmt.Println("Daftar Pinjaman Buku")

			if len(Library.Borrowed) < 1 {
				fmt.Println("Belum ada pinjaman buku")
			} else {
				for key := range Library.Borrowed {
					var borrowedStudent entity.Student

					for _, student := range Library.Student {
						if student.ID == key {
							borrowedStudent = student
						}
					}

					fmt.Printf("ID %d Nama: %s\n", key, borrowedStudent.Name)

					for _, book := range Library.Borrowed[key] {
						fmt.Printf("- ID: %d | Judul: %s | Penulis: %s\n", book.ID, book.Title, book.Author)
					}
				}
			}
		case 3:
			fmt.Print("Judul: ")
			title, _ := reader.ReadString('\n')
			title = strings.TrimSpace(title)

			fmt.Print("Penulis: ")
			author, _ := reader.ReadString('\n')
			author = strings.TrimSpace(author)

			book := entity.Book{
				ID:        len(Library.Book) + 1,
				Title:     title,
				Author:    author,
				Available: true,
			}
			Library.Book = append(Library.Book, book)

			fmt.Println("Berhasil menambahkan buku", title)
		case 4:
			fmt.Print("ID Buku: ")
			idStr, _ := reader.ReadString('\n')
			idStr = strings.TrimSpace(idStr)
			id, _ := strconv.Atoi(idStr)

			for i := range Library.Book {
				book := &Library.Book[i]
				if book.ID == id {
					fmt.Print("Judul: ")
					title, _ := reader.ReadString('\n')
					title = strings.TrimSpace(title)

					fmt.Print("Penulis: ")
					author, _ := reader.ReadString('\n')
					author = strings.TrimSpace(author)

					if title != "" {
						book.Title = title
					}
					if author != "" {
						book.Author = author
					}
					fmt.Println("Berhasil mengedit Buku ID", id)
					break
				}
			}
		case 5:
			fmt.Print("ID Buku: ")
			idStr, _ := reader.ReadString('\n')
			idStr = strings.TrimSpace(idStr)
			id, _ := strconv.Atoi(idStr)

			newList := []entity.Book{}
			canDelete := true

			for _, book := range Library.Book {
				if book.ID == id {
					if !book.Available {
						fmt.Println("Buku sedang dipinjam, tidak dapat dihapus")
						canDelete = false
						break
					}
				}
			}

			if canDelete {
				for _, book := range Library.Book {
					if book.ID != id {
						newList = append(newList, book)
					}
				}
				fmt.Println("Berhasil menghapus buku")
			}
			Library.Book = newList

		case 6:
			CurrentUser = entity.SessionUser{}
			break mainLoop
		}
	}
}

func studentActivity() {
	reader := bufio.NewReader(os.Stdin)

mainLoop:
	for {
		fmt.Print("1. Pinjam Buku\n2. Kembalikan Buku\n3. Daftar Buku\n4. Daftar Pinjaman (Me)\n5. Logout\nPilihan: ")
		actStr, _ := reader.ReadString('\n')
		actStr = strings.TrimSpace(actStr)
		act, _ := strconv.Atoi(actStr)

		switch act {
		case 1:
			fmt.Print("Masukkan ID Buku: ")
			idStr, _ := reader.ReadString('\n')
			idStr = strings.TrimSpace(idStr)
			id, _ := strconv.Atoi(idStr)

			for i, book := range Library.Book {
				if book.ID == id {
					if !book.Available {
						fmt.Println("Gagal, Buku sedang dipinjam!")
					} else {
						Library.Book[i].Available = false
						Library.Borrowed[CurrentUser.ID] = append(Library.Borrowed[CurrentUser.ID], book)
						fmt.Printf("Berhasil meminjam Buku %s\n", book.Title)
					}
					break
				}
			}

		case 2:
			if len(Library.Borrowed[CurrentUser.ID]) < 1 {
				fmt.Println("Tidak ada buku yang dipinjam")
			} else {
				newList := []entity.Book{}
				isAvailable := false

				fmt.Print("Masukkan ID Buku: ")
				idStr, _ := reader.ReadString('\n')
				idStr = strings.TrimSpace(idStr)
				id, _ := strconv.Atoi(idStr)

				for _, book := range Library.Borrowed[CurrentUser.ID] {
					if book.ID != id {
						newList = append(newList, book)
					} else {
						isAvailable = true
					}
				}

				if isAvailable {
					for i, book := range Library.Book {
						if book.ID == id {
							Library.Book[i].Available = true
						}
					}
				}

				fmt.Println("Berhasil mengembalikan buku")
				fmt.Println(Library.Borrowed[CurrentUser.ID])
				Library.Borrowed[CurrentUser.ID] = newList
			}
		case 3:
			fmt.Println("Daftar Buku, Available (A) Borrowed (B)")

			if len(Library.Book) < 1 {
				fmt.Println("Belum ada buku")
			} else {
				for _, book := range Library.Book {
					isAvailable := "(A)"

					if !book.Available {
						isAvailable = "(B)"
					}
					fmt.Printf("%s | ID: %d | Judul: %s | Penulis: %s\n", isAvailable, book.ID, book.Title, book.Author)
				}
			}
		case 4:
			fmt.Println("Daftar Buku yang Dipinjam")

			borrowedBook := Library.Borrowed[CurrentUser.ID]

			for _, book := range borrowedBook {
				fmt.Printf("ID %d | Judul: %s | Penulis: %s\n", book.ID, book.Title, book.Author)
			}
		case 5:
			CurrentUser = entity.SessionUser{}
			break mainLoop
		}
	}
}

package entity

type Library struct {
	Book      []Book
	Librarian []Librarian
	Student   []Student
	Borrowed  map[int][]Book
}

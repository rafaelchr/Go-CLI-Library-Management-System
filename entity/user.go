package entity

type Role string

const (
	LibrarianRole Role = "librarian"
	StudentRole   Role = "student"
)

type Librarian struct {
	ID       int
	Name     string
	Password string
	Role     Role
}

type Student struct {
	ID       int
	Name     string
	Password string
	Role     Role
}

type SessionUser struct {
	ID   int
	Name string
	Role Role
}

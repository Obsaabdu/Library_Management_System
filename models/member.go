// member.go defines the Member model for the Library Management System.
package models

// Member represents a library member and their borrowed books.
type Member struct {
	ID            int
	Name          string
	BorrowedBooks []Book
}

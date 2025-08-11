// book.go defines the Book model and related types for the Library Management System.
package models

// BookStatus represents the status of a book (available or borrowed).
type BookStatus string

// Constants for possible book statuses.
const (
	StatusAvailable BookStatus = "Available"
	StatusBorrowed  BookStatus = "Borrowed"
)

// Book represents a book in the library.
type Book struct {
	ID     int
	Title  string
	Author string
	Status BookStatus
	BorrowedBy int
}

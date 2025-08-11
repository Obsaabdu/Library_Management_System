package services

import (
	"errors"
	"fmt"
	"library_management/models"
)

// Library represents the core library data and operations.
type Library struct {
	books        map[int]models.Book
	members      map[int]models.Member
	nextBookID   int
	nextMemberID int
}

// NewLibrary creates and returns a new Library instance.
func NewLibrary() *Library {
	return &Library{
		books:        make(map[int]models.Book),
		members:      make(map[int]models.Member),
		nextBookID:   1,
		nextMemberID: 1,
	}
}

// AddBook adds a new book to the library and assigns it a unique ID.
func (l *Library) AddBook(book models.Book) {
	book.ID = l.nextBookID
	l.nextBookID++
	l.books[book.ID] = book
}

// RemoveBook removes a book from the library by its ID.
func (l *Library) RemoveBook(bookID int) error {
	book, exists := l.books[bookID]
	if !exists {
		return fmt.Errorf("book with ID %d not found", bookID)
	}
	if book.Status == models.StatusBorrowed {
		return fmt.Errorf("cannot remove book that is currently borrowed")
	}
	delete(l.books, bookID)
	return nil
}

// BorrowBook allows a member to borrow a book if available. Returns an error if not possible.
func (l *Library) BorrowBook(bookID int, memberID int) error {
	book, ok := l.books[bookID]
	if !ok {
		return errors.New("book not found")
	}
	if book.Status == models.StatusBorrowed {
		return errors.New("book is already borrowed")
	}

	member, ok := l.members[memberID]
	if !ok {
		return errors.New("member not found")
	}

	book.Status = models.StatusBorrowed
	book.BorrowedBy = memberID
	l.books[bookID] = book

	member.BorrowedBooks = append(member.BorrowedBooks, book)
	l.members[memberID] = member

	return nil
}

// ReturnBook allows a member to return a borrowed book. Returns an error if not possible.
func (l *Library) ReturnBook(bookID int, memberID int) error {
	book, ok := l.books[bookID]
	if !ok {
		return errors.New("book not found")
	}
	if book.Status == models.StatusAvailable {
		return errors.New("book is not borrowed")
	}

	member, ok := l.members[memberID]
	if !ok {
		return errors.New("member not found")
	}

	if memberID != book.BorrowedBy {
		return errors.New("book is not borrowed by this member")
	}

	book.Status = models.StatusAvailable
	book.BorrowedBy = 0
	l.books[bookID] = book

	updatedBooks := []models.Book{}
	for _, b := range member.BorrowedBooks {
		if b.ID != bookID {
			updatedBooks = append(updatedBooks, b)
		}
	}
	member.BorrowedBooks = updatedBooks
	l.members[memberID] = member

	return nil
}

// ListAvailableBooks returns a slice of all available books in the library.
func (l *Library) ListAvailableBooks() []models.Book {
	available := []models.Book{}
	for _, book := range l.books {
		if book.Status == models.StatusAvailable {
			available = append(available, book)
		}
	}
	return available
}

// ListBorrowedBooks returns a slice of books borrowed by the specified member.
func (l *Library) ListBorrowedBooks(memberID int) []models.Book {
	member, ok := l.members[memberID]
	if !ok {
		// return errors.New("member with ID %d not found", memberID)
		return []models.Book{}
	}
	return member.BorrowedBooks
}

func (l *Library) AddMember(member models.Member) {
	member.ID = l.nextMemberID
	l.nextMemberID++
	l.members[member.ID] = member
}

package services

import (
	"errors"
	"library_management/models"
)

type LibraryManager interface {
	AddBook(book models.Book)
	RemoveBook(bookID int)
	BorrowBook(bookID int, memberID int) error
	ReturnBook(bookID int, memberID int) error
	ListAvailableBooks() []models.Book
	ListBorrowedBooks(memberID int) []models.Book
}


type Library struct {
	books map[int]models.Book
	members map[int]models.Member
	nextBookID int
	nextMemberID int
}

func NewLibrary() *Library{
	return &Library{
		books: make(map[int]models.Book),
		members: make(map[int]models.Member),
		nextBookID: 1,
		nextMemberID: 1,
	}
}

func (l *Library) AddBook(book models.Book) {
	book.ID = l.nextBookID
	l.nextBookID++
	l.books[book.ID] = book
}

func (l *Library) RemoveBook(bookID int) {
	delete(l.books, bookID)
}

func (l *Library) BorrowBook(bookID int, memberID int) error {
	book, ok := l.books[bookID]
	if !ok {
		return errors.New("book not found")
	}
	if book.Status == "Borrowed" {
		return errors.New("book is already borrowed")
	}

	member, ok := l.members[memberID]
	if !ok {
		member = models.Member{
			ID: memberID,
			Name: "Member " + string(rune(memberID)),
			BorrowedBooks: []models.Book{},
		}
		l.members[memberID] = member
	}

	book.Status = "Borrowed"
	l.books[bookID] = book

	member.BorrowedBooks = append(member.BorrowedBooks, book)
	l.members[memberID] = member

	return nil
}


func (l *Library) ReturnBook(bookID int, memberID int) error {
	book, ok := l.books[bookID]
	if !ok {
		return errors.New("book not found")
	}
	if book.Status == "Available" {
		return errors.New("book is not borrowed")
	}

	member, ok := l.members[memberID]
	if !ok {
		return errors.New("member not found")
	}

	book.Status = "Available"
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

func (l *Library) ListAvailableBooks() []models.Book {
	available := []models.Book{}
	for _, book := range l.books {
		if book.Status == "Available" {
			available = append(available, book)
		}
	}
	return available
}

func (l *Library) ListBorrowedBooks(memberID int) []models.Book {
	member, ok := l.members[memberID]
	if !ok {
		return []models.Book{}
	}
	return member.BorrowedBooks
}



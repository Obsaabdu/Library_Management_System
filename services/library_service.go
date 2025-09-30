package services

import (
	"errors"
	"library_management_system/models"
)

type Library struct {
	books        map[int]models.Book
	members      map[int]models.Member
	nextBookID   int
	nextMemberID int
}

type LibraryManager interface {
	AddBook(book models.Book)
	RemoveBook(bookID int)
	BorrowBook(bookID, memberID int) error
	ReturnBook(bookID, memberID int) error
	AddMember(member models.Member)
	RemoveMember(memberID int)
	ListMembers() []models.Member
	ListAvailableBooks() []models.Book
	ListBorrowedBooksByMember(memberID int) []models.Book
}

func NewLibrary() *Library {
	return &Library{
		books:        make(map[int]models.Book),
		members:      make(map[int]models.Member),
		nextBookID:   1,
		nextMemberID: 1,
	}
}

func (l *Library) AddMember(member models.Member) {
	member.ID = l.nextMemberID
	l.members[member.ID] = member
	l.nextMemberID++
}

func (l *Library) RemoveMember(memberID int) {
	delete(l.members, memberID)
}

func (l *Library) AddBook(book models.Book) {
	book.ID = l.nextBookID
	l.books[book.ID] = book
	l.nextBookID++
}

func (l *Library) RemoveBook(bookID int) {
	delete(l.books, bookID)
}

func (l *Library) BorrowBook(bookID, memberID int) error {
	book, ok := l.books[bookID]
	if !ok {
		return errors.New("book is not found")
	}

	if book.Status == "borrowed" {
		return errors.New("book is borrowed by someone")
	}

	member, ok := l.members[memberID]
	if !ok {
		return errors.New("member is not found")
	}

	book.Status = "borrowed"
	member.BorrowedBooks[bookID] = book
	return nil

}

func (l *Library) ReturnBook(bookID, memberID int) error {
	book, ok := l.books[bookID]
	if !ok {
		return errors.New("book is not found")
	}

	if book.Status == "available" {
		return errors.New("book is not borrowed")
	}

	member, ok := l.members[memberID]
	if !ok {
		return errors.New("member is not found")
	}

	_, ok = member.BorrowedBooks[bookID]
	if !ok {
		return errors.New("book is not borrowed by this member")
	}

	delete(member.BorrowedBooks, bookID)
	book.Status = "available"

	return nil
}

func (l *Library) ListMembers() []models.Member {
	members := []models.Member{}
	for _, member := range l.members {
		members = append(members, member)
	}

	return members
}

func (l *Library) ListAvailableBooks() []models.Book {
	books := []models.Book{}
	for _, book := range l.books {
		if book.Status == "available" {
			books = append(books, book)
		}
	}

	return books
}

func (l *Library) ListBorrowedBooksByMember(memberID int) []models.Book {
	member, ok := l.members[memberID]
	if !ok {
		return []models.Book{}
	}
	books := []models.Book{}
	for _, book := range member.BorrowedBooks {
		books = append(books, book)
	}

	return books
}

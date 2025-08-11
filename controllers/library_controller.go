package controllers

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"time"

	"library_management/models"
	"library_management/services"
)

// Start launches the main menu loop for the Library Management System CLI.
func Start(service services.LibraryManager) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\nWelcome to Library Management System")
		fmt.Println("1. Add Book")
		fmt.Println("2. Remove Book")
		fmt.Println("3. Borrow Book")
		fmt.Println("4. Return Book")
		fmt.Println("5. List Available Books")
		fmt.Println("6. List Borrowed Books by Member")
		fmt.Println("7. Add Member")
		fmt.Println("0. Exit")
		fmt.Print("Enter your choice: ")

		scanner.Scan()
		choice := scanner.Text()

		switch choice {
		case "1":
			addBookHandler(service, scanner)
		case "2":
			removeBookHandler(service, scanner)
		case "3":
			borrowBookHandler(service, scanner)
		case "4":
			returnBookHandler(service, scanner)
		case "5":
			listAvailableBooksHandler(service)
		case "6":
			listBorrowedBooksHandler(service, scanner)
		case "7":
			addMemberHandler(service, scanner)
		case "0":
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Invalid choice. Please try again.")
		}
	}
}

// addBookHandler handles user input to add a new book to the library.
func addBookHandler(service services.LibraryManager, scanner *bufio.Scanner) {
	fmt.Print("Enter book title: ")
	scanner.Scan()
	title := scanner.Text()

	fmt.Print("Enter book author: ")
	scanner.Scan()
	author := scanner.Text()

	book := models.Book{
		Title:  title,
		Author: author,
		Status: models.StatusAvailable,
		BorrowedBy: 0,
	}

	service.AddBook(book)
	fmt.Println("Book added successfully!")
	time.Sleep(2 * time.Second)
}

// removeBookHandler handles user input to remove a book from the library by ID.
func removeBookHandler(service services.LibraryManager, scanner *bufio.Scanner) {
	fmt.Print("Enter book ID to remove: ")
	scanner.Scan()
	id, err := strconv.Atoi(scanner.Text())

	if err != nil {
		fmt.Println("Invalid ID.")
		return
	}
	service.RemoveBook(id)
	fmt.Println("Book removerd successfully!")
	time.Sleep(2 * time.Second)
}

// borrowBookHandler handles user input to borrow a book for a member.
func borrowBookHandler(service services.LibraryManager, scanner *bufio.Scanner) {
	fmt.Print("Enter book ID to borrow: ")
	scanner.Scan()
	bookID, err := strconv.Atoi(scanner.Text())
	if err != nil {
		fmt.Println("Invalid book ID.")
		return
	}

	fmt.Print("Enter your member ID: ")
	scanner.Scan()
	memberID, err := strconv.Atoi(scanner.Text())
	if err != nil {
		fmt.Println("Invalid member ID.")
		return
	}

	err = service.BorrowBook(bookID, memberID)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	fmt.Println("Book borrowed successfully!")
	time.Sleep(2 * time.Second)
}

// returnBookHandler handles user input to return a borrowed book for a member.
func returnBookHandler(service services.LibraryManager, scanner *bufio.Scanner) {
	fmt.Print("Enter book ID to return: ")
	scanner.Scan()
	bookID, err := strconv.Atoi(scanner.Text())
	if err != nil {
		fmt.Println("Invalid book ID.")
		return
	}

	fmt.Print("Enter your member ID: ")
	scanner.Scan()
	memberID, err := strconv.Atoi(scanner.Text())
	if err != nil {
		fmt.Println("Invalid member ID.")
		return
	}

	err = service.ReturnBook(bookID, memberID)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Book returned successfully!")
	time.Sleep(2 * time.Second)
}

// listAvailableBooksHandler displays all available books in the library.
func listAvailableBooksHandler(service services.LibraryManager) {
	books := service.ListAvailableBooks()
	if len(books) == 0 {
		fmt.Println("No available books.")
		return
	}
	fmt.Println("Available Books:")
	for _, book := range books {
		fmt.Printf("ID: %d | Title: %s | Author: %s\n", book.ID, book.Title, book.Author)
	}
	time.Sleep(2 * time.Second)
}

// listBorrowedBooksHandler displays all books borrowed by a specific member.
func listBorrowedBooksHandler(service services.LibraryManager, scanner *bufio.Scanner) {
	fmt.Print("Enter member ID: ")
	scanner.Scan()
	memberID, err := strconv.Atoi(scanner.Text())
	if err != nil {
		fmt.Println("Invalid member ID.")
		return
	}

	books := service.ListBorrowedBooks(memberID)
	if len(books) == 0 {
		fmt.Println("No borrowed books for this member.")
		return
	}
	fmt.Println("Borrowed Books:")
	for _, book := range books {
		fmt.Printf("ID: %d | Title: %s | Author: %s\n", book.ID, book.Title, book.Author)
	}
	time.Sleep(2 * time.Second)
}

func addMemberHandler(service services.LibraryManager, scanner *bufio.Scanner) {
	fmt.Print("Enter member name: ")
	scanner.Scan()
	name := scanner.Text()

	if name == "" {
		fmt.Println("Member name cannot empty.")
		return
	}

	member := models.Member{
		Name: name,
		BorrowedBooks: []models.Book{},
	}

	service.AddMember(member)
	fmt.Println("Member added successfully.")
	time.Sleep(2 * time.Second)
}

package controllers

import (
	"bufio"
	"fmt"
	"library_management_system/models"
	"library_management_system/services"
	"os"
	"strconv"
)

func StartController(service services.LibraryManager) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\nWelcome to the Library Management")
		fmt.Println("1. Add Book")
		fmt.Println("2. Remove book")
		fmt.Println("3. Borrow Book")
		fmt.Println("4. Return Book")
		fmt.Println("5. Add Member")
		fmt.Println("6. Remove Member")
		fmt.Println("7. List Members")
		fmt.Println("8. List Available Books")
		fmt.Println("9. List Borrowed Books by Member")
		fmt.Println("0. Exit")
		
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
			addMemberHandler(service, scanner)
		case "6":
			removeMemberHandler(service, scanner)
		case "7":
			listMembersHandler(service)
		case "8":
			listAvailableBooksHandler(service)
		case "9":
			listBorrowedBooksByMemberHandler(service, scanner)
		case "0":
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Invalid choice, Please try again.")
		}
	}
}

func addBookHandler(service services.LibraryManager, scanner *bufio.Scanner) {
	fmt.Print("Enter book title: ")
	scanner.Scan()
	title := scanner.Text()
	
	fmt.Print("Enter book author: ")
	scanner.Scan()
	author := scanner.Text()

	book := models.Book {
		Title: title,
		Author: author,
		Status: "available",	
	}
	service.AddBook(book)
	fmt.Println("Book is added successfully!")
}

func removeBookHandler(service services.LibraryManager, scanner *bufio.Scanner) {
	fmt.Print("Enter book ID: ")
	scanner.Scan()
	
	id, err := strconv.Atoi(scanner.Text())
	if err != nil {
			fmt.Println("Invalid Book Id.")
			return
	}
	service.RemoveBook(id)
	fmt.Println("Book deleted successfully!")

}

func borrowBookHandler(service services.LibraryManager, scanner *bufio.Scanner) {
	fmt.Print("Enter book ID to borrow: ")
	scanner.Scan()
	bookID, err := strconv.Atoi(scanner.Text())
	if err != nil {
			fmt.Println("Invalid Book ID.")
			return
	}

	fmt.Print("Enter member ID: ")
	scanner.Scan()
	memberID, err := strconv.Atoi(scanner.Text())
	if err != nil {
			fmt.Println("Invalid Member ID.")
			return
	}

	service.BorrowBook(bookID, memberID)
	fmt.Println("Book borrowed successfully!")
}

func returnBookHandler(service services.LibraryManager, scanner *bufio.Scanner) {
	fmt.Print("Enter book ID to return: ")
	scanner.Scan()
	bookID, err := strconv.Atoi(scanner.Text())
	if err != nil {
			fmt.Println("Invalid Book ID.")
			return
	}

	fmt.Print("Enter member ID: ")
	scanner.Scan()
	memberID, err := strconv.Atoi(scanner.Text())
	if err != nil {
			fmt.Println("Invalid Member ID.")
			return
	}

	service.ReturnBook(bookID, memberID)
	fmt.Println("Book returned successfully!")
}

func addMemberHandler(service services.LibraryManager, scanner *bufio.Scanner) {
	fmt.Print("Enter a name: ")
	scanner.Scan()
	name := scanner.Text()

	member := models.Member{
		Name: name,
		BorrowedBooks: make(map[int]models.Book),
	}

	service.AddMember(member)
	fmt.Println("Member added successfully!")
}

func removeMemberHandler(service services.LibraryManager, scanner *bufio.Scanner) {
	fmt.Print("Enter member ID: ")
	scanner.Scan()
	
	id, err := strconv.Atoi(scanner.Text())
	if err != nil {
			fmt.Println("Invalid id.")
			return
	}

	service.RemoveMember(id)
	fmt.Println("Member removed successfully!")
}

func listMembersHandler(service services.LibraryManager) {
	members := service.ListMembers()
	if len(members) == 0 {
		fmt.Println("No Registered Member.")
		return
	}

	fmt.Println("Registered members:")
	for _, member := range members {
		fmt.Printf("ID: %d | Name: %s \n", member.ID, member.Name)
	}

}

func listAvailableBooksHandler(service services.LibraryManager) {
	books := service.ListAvailableBooks()
	if len(books) == 0 {
		fmt.Println("No available books!")
		return
	}
	fmt.Println("Available Books:")
	for _, book := range books {
		fmt.Printf("ID: %d | Title %s | Author %s \n", book.ID, book.Title, book.Author)
	}
}

func listBorrowedBooksByMemberHandler(service services.LibraryManager, scanner *bufio.Scanner) {
	fmt.Print("Enter member ID: ")
	scanner.Scan()
	
	id, err := strconv.Atoi(scanner.Text())
	if err != nil {
			fmt.Println("Invalid id.")
			return
	}

	books := service.ListBorrowedBooksByMember(id)
	if len(books) == 0 {
		fmt.Println("No borrowed books for this member.")
		return
	}

	fmt.Println("Borrowed Books:")
	for _, book := range books {
		fmt.Printf("ID: %d | Title %s | Author %s \n", book.ID, book.Title, book.Author)
	}
}


# 📚 Library Management System Documentation

## 🎯 Objective
A simple **console-based Library Management System** built with Go. This project demonstrates:
- Structs
- Interfaces
- Methods
- Maps & Slices
- Console interaction

---

## 📁 Folder Structure
```
library_management/
├── main.go
├── go.mod
├── controllers/
│   └── library_controller.go
├── models/
│   ├── book.go
│   └── member.go
├── services/
│   └── library_service.go
└── docs/
    └── documentation.md
```

---

## 📦 Components Overview

### 🔹 `models/`
- `book.go`: Contains the `Book` struct with fields `ID`, `Title`, `Author`, and `Status`.
- `member.go`: Contains the `Member` struct with fields `ID`, `Name`, and `BorrowedBooks`.

### 🔹 `services/`
- `library_service.go`: Defines the `LibraryManager` interface and `Library` struct which stores books and members in maps.
- Implements business logic: adding, removing, borrowing, returning, and listing books.

### 🔹 `controllers/`
- `library_controller.go`: Handles all console input/output.
- Maps menu choices to service methods.

### 🔹 `main.go`
- Entry point. Initializes the library and starts the controller.

---

## 📋 Features

| Feature | Description |
|--------|-------------|
| Add Book | Adds a book to the library |
| Remove Book | Removes a book by ID |
| Borrow Book | Marks a book as borrowed by a member |
| Return Book | Returns a borrowed book |
| List Available Books | Shows all available books |
| List Borrowed Books | Shows all books borrowed by a specific member |

---

## 🧪 Example Console Interaction
```
Library Management System
1. Add Book
2. Remove Book
3. Borrow Book
4. Return Book
5. List Available Books
6. List Borrowed Books by Member
0. Exit
Enter your choice: 1
Enter book title: The Go Programming Language
Enter book author: Alan A. A. Donovan
Book added successfully!
```

---

## 🚨 Error Handling
- Prevents borrowing unavailable books
- Prevents returning unborrowed books
- Handles invalid IDs gracefully

---

## ✅ Evaluation Criteria
- Correct struct/interface usage
- Functionality as per requirements
- Proper error handling
- Clean and maintainable code
- Documentation (this file!)

---

## 👨‍💻 Author
Made with ☕ and Go by a curious developer.

---

Happy coding! 💻✨

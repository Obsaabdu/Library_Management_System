
# Library Management System Documentation

## Overview

This document provides detailed information about the structure, components, and usage of the Library Management System.

## Modules

### models/

- **Book**: Represents a book with fields for ID, Title, Author, and Status.
- **Member**: Represents a library member with fields for ID, Name, and a list of borrowed books.

### services/

- **Library**: Core struct that manages books and members using maps. Handles all business logic for adding/removing books and members, borrowing/returning books, and listing available/borrowed books.
- **LibraryManager (interface)**: Defines the contract for library operations.

### controllers/

- Handles user input and output for the command-line interface. Calls service methods to perform actions.

## Key Operations

### Adding a Book

- Prompts for book details.
- Calls `AddBook` in the service layer.

### Removing a Book

- Prompts for book ID.
- Calls `RemoveBook` in the service layer.

### Borrowing a Book

- Prompts for book ID and member ID.
- Calls `BorrowBook` in the service layer.
- Updates book status and member's borrowed list.

### Returning a Book

- Prompts for book ID and member ID.
- Calls `ReturnBook` in the service layer.
- Updates book status and member's borrowed list.

### Listing Books and Members

- `ListAvailableBooks`: Shows all books with status 'available'.
- `ListBorrowedBooksByMember`: Shows all books borrowed by a specific member.
- `ListMembers`: Shows all registered members.

## Data Flow

1. **User Input**: CLI prompts user for actions.
2. **Controller**: Parses input and calls the appropriate service method.
3. **Service**: Updates models and returns results.
4. **Output**: Controller displays results to the user.

## Error Handling

- Invalid IDs, unavailable books, and other errors are handled with user-friendly messages.

## Extending the System

- Add new fields to `Book` or `Member` in `models/` as needed.
- Implement new features in `services/` and expose them via `controllers/`.

## Example Usage

```
Welcome to the Library Management System
1. Add Book
2. Remove Book
3. Add Member
4. Remove Member
5. Borrow Book
6. Return Book
7. List Available Books
8. List Members
9. Exit
```

## License

MIT

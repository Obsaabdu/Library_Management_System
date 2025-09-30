# Library Management System

A simple command-line Library Management System written in Go. This project allows you to manage books and members, track borrowing and returning of books, and view available and borrowed books.

## Features
- Add, remove, and list books
- Add, remove, and list members
- Borrow and return books
- Track available and borrowed books

## Project Structure
```
Library_Management_System/
├── main.go                # Entry point
├── controllers/           # CLI handlers
├── models/                # Data models (Book, Member)
├── services/              # Business logic
├── docs/
│   └── documentation.md   # Detailed documentation
└── go.mod                 # Go module file
```

## Getting Started

### Prerequisites
- Go 1.18 or later

### Running the Application
1. Clone the repository:
   ```sh
   git clone https://github.com/Obsaabdu/Library_Management_System.git
   cd Library_Management_System
   ```
2. Run the application:
   ```sh
   go run .
   ```

## Usage
Follow the on-screen menu to add books, add members, borrow/return books, and view lists.

## Contributing
Pull requests are welcome. For major changes, please open an issue first to discuss what you would like to change.

## License
[MIT](LICENSE)

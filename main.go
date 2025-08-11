// main.go is the entry point for the Library Management System application.
package main

// Imports controllers and services packages and starts the application.
import (
	"library_management/controllers"
	"library_management/services"
)

// main initializes the library and starts the CLI.
func main() {
	library := services.NewLibrary()
	controllers.Start(library)
}

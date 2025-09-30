package main

import (
	"library_management_system/controllers"
	"library_management_system/services"
)

func main() {
	library := services.NewLibrary()
	controllers.StartController(library)
}
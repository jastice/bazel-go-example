package main

import (
	"fmt"
	"complex_go_project/pkg/database"
)

func Register(db *database.DB, username, password string) int {
	return db.AddUser(username, password)
}

func main() {
	db := database.NewDB()
	id := Register(db, "admin", "secret")
	fmt.Printf("User registered with ID %d\n", id)
}
package main

import (
	"fmt"
	"complex_go_project/pkg/database"
	"complex_go_project/pkg/encryption"
	"complex_go_project/pkg/mathutil"
)

func main() {
	fmt.Println("API Gateway starting...")
	db := database.NewDB()
	db.AddUser("gateway_admin", "admin_pass")
	enc := encryption.EncryptPayload("healthcheck", mathutil.RecursiveFibonacci(4))
	fmt.Println("Status:", enc)
}
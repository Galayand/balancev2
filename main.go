// /main.go
package main

import (
	"balance/app"
	"balance/db"
	"balance/ui"
	"log"
)

func main() {
	// Initialize the database
	database, err := db.InitDB("finance.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// Create and run the application
	financeApp := app.NewApp(database)
	
	// Show login screen first
	ui.ShowLoginScreen(financeApp)
	
	financeApp.Run()
}

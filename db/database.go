// /db/database.go
package db

import (
	"database/sql"
	"balance/utils"
	"log"

	_ "modernc.org/sqlite"
)

// InitDB initializes the database and creates tables if they don't exist.
// It also creates a default admin user on the first run.
func InitDB(filepath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", filepath)
	if err != nil {
		return nil, err
	}

	// Create users table
	_, err = db.Exec(`
    CREATE TABLE IF NOT EXISTS users (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        username TEXT UNIQUE NOT NULL,
        password TEXT NOT NULL,
        role TEXT NOT NULL
    );`)
	if err != nil {
		return nil, err
	}

	// Create accounts table
	_, err = db.Exec(`
    CREATE TABLE IF NOT EXISTS accounts (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        user_id INTEGER,
        name TEXT NOT NULL,
        currency TEXT NOT NULL,
        balance REAL NOT NULL,
        daily_limit REAL,
        monthly_limit REAL,
        FOREIGN KEY (user_id) REFERENCES users (id)
    );`)
	if err != nil {
		return nil, err
	}

	// Create transactions table
	_, err = db.Exec(`
    CREATE TABLE IF NOT EXISTS transactions (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        account_id INTEGER,
        type TEXT NOT NULL,
        amount REAL NOT NULL,
        note TEXT,
        timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
        FOREIGN KEY (account_id) REFERENCES accounts (id)
    );`)
	if err != nil {
		return nil, err
	}

	// First-run setup: Create default admin user
	userRepo := NewUserRepository(db)
	users, err := userRepo.GetAllUsers()
	if err != nil {
		return nil, err
	}

	if len(users) == 0 {
		log.Println("No users found. Creating default admin user.")
		hashedPassword, err := utils.HashPassword("password")
		if err != nil {
			return nil, err
		}
		_, err = db.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, ?)", "admin", hashedPassword, "admin")
		if err != nil {
			return nil, err
		}
		log.Println("Default admin user created with username 'admin' and password 'password'.")
	}

	return db, nil
}
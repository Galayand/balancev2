// /app/app.go
package app

import (
	"balance/db"
	"balance/models"
	"database/sql"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

type App struct {
	FyneApp fyne.App
	DB      *sql.DB

	// Repositories
	UserRepo        *db.UserRepository
	AccountRepo     *db.AccountRepository
	TransactionRepo *db.TransactionRepository

	// State
	MainWindow      fyne.Window
	LoggedInUser    *models.User
	RefreshTriggers map[string]func() // To refresh UI components
}

func NewApp(database *sql.DB) *App {
	fyneApp := app.New()

	return &App{
		FyneApp:         fyneApp,
		DB:              database,
		UserRepo:        db.NewUserRepository(database),
		AccountRepo:     db.NewAccountRepository(database),
		TransactionRepo: db.NewTransactionRepository(database),
		LoggedInUser:    nil, // Initialize as nil
		RefreshTriggers: make(map[string]func()),
	}
}

func (a *App) Run() {
	a.FyneApp.Run()
}

// RefreshAll refreshes all registered UI components.
func (a *App) RefreshAll() {
	for _, trigger := range a.RefreshTriggers {
		if trigger != nil {
			trigger()
		}
	}
}

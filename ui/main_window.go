// /ui/main_window.go
package ui

import (
	"balance/app"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

func ShowMainWindow(a *app.App) {
	a.MainWindow = a.FyneApp.NewWindow("Personal Finance Manager")
	a.MainWindow.Resize(fyne.NewSize(1200, 800))
	a.MainWindow.SetMaster()

	tabs := container.NewAppTabs(
		container.NewTabItemWithIcon("Dashboard", theme.HomeIcon(), createDashboardTab(a)),
		container.NewTabItemWithIcon("Transactions", theme.ListIcon(), createTransactionsTab(a)),
	)

	// Admin-only tabs - add nil check to prevent crashes
	if a.LoggedInUser != nil && a.LoggedInUser.Role == "admin" {
		tabs.Append(container.NewTabItemWithIcon("Manage Accounts", theme.StorageIcon(), createAccountsTab(a)))
		tabs.Append(container.NewTabItemWithIcon("User Management", theme.AccountIcon(), createUserManagementTab(a)))
	}

	a.MainWindow.SetContent(tabs)

	a.MainWindow.SetOnClosed(func() {
		a.FyneApp.Quit()
	})

	a.MainWindow.Show()
}
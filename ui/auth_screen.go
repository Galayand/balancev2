// /ui/auth_screen.go
package ui

import (
	"balance/app"
	"balance/auth"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func ShowLoginScreen(a *app.App) {
	loginWindow := a.FyneApp.NewWindow("Login")
	loginWindow.Resize(fyne.NewSize(400, 200))
	loginWindow.SetMaster()

	usernameEntry := widget.NewEntry()
	usernameEntry.SetPlaceHolder("Username")
	passwordEntry := widget.NewPasswordEntry()
	passwordEntry.SetPlaceHolder("Password")
	
	errorLabel := widget.NewLabel("")
	errorLabel.Hide()

	loginForm := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Username", Widget: usernameEntry},
			{Text: "Password", Widget: passwordEntry},
		},
		OnSubmit: func() {
			user, err := auth.AuthenticateUser(a.UserRepo, usernameEntry.Text, passwordEntry.Text)
			if err != nil {
				errorLabel.SetText(err.Error())
				errorLabel.Show()
				return
			}
			a.LoggedInUser = user
			loginWindow.Hide()
			ShowMainWindow(a)
		},
	}
	
	registerBtn := widget.NewButton("Register New User", func() {
		showRegistrationDialog(a, loginWindow)
	})


	loginWindow.SetContent(container.NewVBox(
		widget.NewLabel("Welcome to Personal Finance Manager"),
		loginForm,
		registerBtn,
		errorLabel,
	))

	loginWindow.Show()
}

func showRegistrationDialog(a *app.App, parent fyne.Window) {
	usernameEntry := widget.NewEntry()
	passwordEntry := widget.NewPasswordEntry()
	roleSelect := widget.NewSelect([]string{"user"}, nil) // Default users can only be 'user' role
	roleSelect.SetSelected("user")


	formItems := []*widget.FormItem{
		{Text: "Username", Widget: usernameEntry},
		{Text: "Password", Widget: passwordEntry},
		{Text: "Role", Widget: roleSelect},
	}

	regDialog := dialog.NewForm("Register New User", "Register", "Cancel", formItems, func(ok bool) {
		if !ok {
			return
		}
		
		// Validate input
		if usernameEntry.Text == "" || passwordEntry.Text == "" {
			dialog.ShowError(fmt.Errorf("username and password cannot be empty"), parent)
			return
		}
		
		// Register the new user with default 'user' role
		_, err := auth.RegisterUser(a.UserRepo, usernameEntry.Text, passwordEntry.Text, "user")
		if err != nil {
			dialog.ShowError(err, parent)
			return
		}
		dialog.ShowInformation("Success", "User registered successfully. You can now log in.", parent)
	}, parent)

	regDialog.Resize(fyne.NewSize(400, 250))
	regDialog.Show()
}
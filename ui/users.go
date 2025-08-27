// /ui/users.go
package ui

import (
	"balance/app"
	"balance/auth"
	"balance/models"
	"balance/utils"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func createUserManagementTab(a *app.App) fyne.CanvasObject {
	var users []models.User

	userList := widget.NewList(
		func() int {
			return len(users)
		},
		func() fyne.CanvasObject {
			return container.NewBorder(
				nil, nil,
				widget.NewLabel("Username (Role)"),
				container.NewHBox(
					widget.NewButton("Change Password", nil),
					widget.NewButton("Delete", nil),
				),
			)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			user := users[i]
			c := o.(*fyne.Container)
			
			c.Objects[1].(*widget.Label).SetText(fmt.Sprintf("%s (%s)", user.Username, user.Role))
			
			hbox := c.Objects[0].(*fyne.Container)
			changePassBtn := hbox.Objects[0].(*widget.Button)
			deleteBtn := hbox.Objects[1].(*widget.Button)

			changePassBtn.OnTapped = func() {
				showChangePasswordDialog(a, &user)
			}
			
			// Prevent admin from deleting themselves
			if user.ID == a.LoggedInUser.ID {
				deleteBtn.Disable()
			} else {
				deleteBtn.Enable()
				deleteBtn.OnTapped = func() {
					dialog.ShowConfirm("Confirm Delete", fmt.Sprintf("Delete user '%s'?", user.Username), func(ok bool) {
						if !ok { return }
						err := a.UserRepo.DeleteUser(user.ID)
						if err != nil {
							dialog.ShowError(err, a.MainWindow)
							return
						}
						dialog.ShowInformation("Success", "User deleted.", a.MainWindow)
						a.RefreshTriggers["users"]()
					}, a.MainWindow)
				}
			}
		},
	)

	refresh := func() {
		var err error
		users, err = a.UserRepo.GetAllUsers()
		if err != nil {
			dialog.ShowError(err, a.MainWindow)
		}
		userList.Refresh()
	}

	a.RefreshTriggers["users"] = refresh
	refresh()

	addUserBtn := widget.NewButton("Create New User", func() {
		showCreateUserDialog(a)
	})

	return container.NewBorder(nil, addUserBtn, nil, nil, userList)
}

func showCreateUserDialog(a *app.App) {
	usernameEntry := widget.NewEntry()
	passwordEntry := widget.NewPasswordEntry()
	roleSelect := widget.NewSelect([]string{"user", "admin"}, nil)
	roleSelect.SetSelected("user")

	formItems := []*widget.FormItem{
		{Text: "Username", Widget: usernameEntry},
		{Text: "Password", Widget: passwordEntry},
		{Text: "Role", Widget: roleSelect},
	}

	dialog.ShowForm("Create New User", "Create", "Cancel", formItems, func(ok bool) {
		if !ok || usernameEntry.Text == "" || passwordEntry.Text == "" {
			return
		}
		
		_, err := auth.RegisterUser(a.UserRepo, usernameEntry.Text, passwordEntry.Text, roleSelect.Selected)
		if err != nil {
			dialog.ShowError(err, a.MainWindow)
			return
		}
		dialog.ShowInformation("Success", "User created successfully.", a.MainWindow)
		a.RefreshTriggers["users"]()
	}, a.MainWindow)
}

func showChangePasswordDialog(a *app.App, user *models.User) {
	passwordEntry := widget.NewPasswordEntry()
	
	formItems := []*widget.FormItem{
		{Text: "New Password", Widget: passwordEntry},
	}
	
	dialog.ShowForm(fmt.Sprintf("Change Password for %s", user.Username), "Save", "Cancel", formItems, func(ok bool) {
		if !ok || passwordEntry.Text == "" {
			return
		}
		
		newHashedPassword, err := utils.HashPassword(passwordEntry.Text)
		if err != nil {
			dialog.ShowError(err, a.MainWindow)
			return
		}
		
		err = a.UserRepo.UpdateUserPassword(user.ID, newHashedPassword)
		if err != nil {
			dialog.ShowError(err, a.MainWindow)
			return
		}
		dialog.ShowInformation("Success", "Password updated.", a.MainWindow)
	}, a.MainWindow)
}
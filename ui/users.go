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

	// Create error label for user management
	errorLabel := widget.NewLabel("")
	errorLabel.Hide()
	errorLabel.Wrapping = fyne.TextWrapWord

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
			if i >= len(users) {
				return // Safety check
			}
			user := users[i]
			
			// Safe type assertion with error handling
			c, ok := o.(*fyne.Container)
			if !ok {
				fmt.Printf("Warning: Expected *fyne.Container but got %T\n", o)
				return
			}
			
			// Safe access to container objects with comprehensive bounds checking
			if len(c.Objects) >= 2 {
				if label, ok := c.Objects[1].(*widget.Label); ok {
					label.SetText(fmt.Sprintf("%s (%s)", user.Username, user.Role))
				} else {
					fmt.Printf("Warning: Expected *widget.Label at index 1 but got %T\n", c.Objects[1])
				}
			}
			
			if len(c.Objects) >= 1 {
				if hbox, ok := c.Objects[0].(*fyne.Container); ok {
					if len(hbox.Objects) >= 2 {
						changePassBtn, changeOk := hbox.Objects[0].(*widget.Button)
						deleteBtn, deleteOk := hbox.Objects[1].(*widget.Button)
						
						if changeOk {
							changePassBtn.OnTapped = func() {
								showChangePasswordDialog(a, &user)
							}
						} else {
							fmt.Printf("Warning: Expected *widget.Button at hbox index 0 but got %T\n", hbox.Objects[0])
						}
						
						if deleteOk {
							// Prevent admin from deleting themselves with nil check
							if a.LoggedInUser != nil && user.ID == a.LoggedInUser.ID {
								deleteBtn.Disable()
							} else {
								deleteBtn.Enable()
								deleteBtn.OnTapped = func() {
									dialog.ShowConfirm("Confirm Delete", fmt.Sprintf("Delete user '%s'?", user.Username), func(ok bool) {
										if !ok { return }
										err := a.UserRepo.DeleteUser(user.ID)
										if err != nil {
											dialog.ShowError(fmt.Errorf("Failed to delete user: %v", err), a.MainWindow)
											return
										}
										dialog.ShowInformation("Success", "User deleted successfully.", a.MainWindow)
										a.RefreshTriggers["users"]()
									}, a.MainWindow)
								}
							}
						} else {
							fmt.Printf("Warning: Expected *widget.Button at hbox index 1 but got %T\n", hbox.Objects[1])
						}
					} else {
						fmt.Printf("Warning: HBox container has insufficient objects: %d\n", len(hbox.Objects))
					}
				} else {
					fmt.Printf("Warning: Expected *fyne.Container at index 0 but got %T\n", c.Objects[0])
				}
			}
		},
	)

	refresh := func() {
		var err error
		users, err = a.UserRepo.GetAllUsers()
		if err != nil {
			errorLabel.SetText(fmt.Sprintf("Error loading users: %v", err))
			errorLabel.Show()
			users = []models.User{} // Set empty slice to prevent crashes
			dialog.ShowError(fmt.Errorf("Failed to load users: %v", err), a.MainWindow)
		} else {
			errorLabel.Hide()
		}
		userList.Refresh()
	}

	a.RefreshTriggers["users"] = refresh
	refresh()

	addUserBtn := widget.NewButton("Create New User", func() {
		showCreateUserDialog(a)
	})

	// Create a container with error label and user list
	content := container.NewBorder(
		nil, 
		addUserBtn, 
		nil, 
		nil, 
		container.NewVBox(
			errorLabel,
			userList,
		),
	)

	return content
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
		if !ok {
			return
		}
		
		// Validate input
		if usernameEntry.Text == "" {
			dialog.ShowError(fmt.Errorf("Username cannot be empty"), a.MainWindow)
			return
		}
		if passwordEntry.Text == "" {
			dialog.ShowError(fmt.Errorf("Password cannot be empty"), a.MainWindow)
			return
		}
		if roleSelect.Selected == "" {
			dialog.ShowError(fmt.Errorf("Please select a role"), a.MainWindow)
			return
		}
		
		_, err := auth.RegisterUser(a.UserRepo, usernameEntry.Text, passwordEntry.Text, roleSelect.Selected)
		if err != nil {
			dialog.ShowError(fmt.Errorf("Failed to create user: %v", err), a.MainWindow)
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
		if !ok {
			return
		}
		
		// Validate input
		if passwordEntry.Text == "" {
			dialog.ShowError(fmt.Errorf("Password cannot be empty"), a.MainWindow)
			return
		}
		
		newHashedPassword, err := utils.HashPassword(passwordEntry.Text)
		if err != nil {
			dialog.ShowError(fmt.Errorf("Failed to hash password: %v", err), a.MainWindow)
			return
		}
		
		err = a.UserRepo.UpdateUserPassword(user.ID, newHashedPassword)
		if err != nil {
			dialog.ShowError(fmt.Errorf("Failed to update password: %v", err), a.MainWindow)
			return
		}
		dialog.ShowInformation("Success", "Password updated successfully.", a.MainWindow)
	}, a.MainWindow)
}

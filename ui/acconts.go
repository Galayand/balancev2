// /ui/accounts.go
package ui

import (
	"balance/app"
	"balance/models"
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func createAccountsTab(a *app.App) fyne.CanvasObject {
	var accounts []models.Account
	
		list := widget.NewList(
		func() int {
			return len(accounts)
		},
		func() fyne.CanvasObject {
			return container.NewHBox(
				widget.NewLabel("Account Name Placeholder"),
				container.NewHBox(
					widget.NewLabel("Balance Placeholder"),
					widget.NewButton("Edit Limits", nil),
				),
			)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			acc := accounts[i]
			c := o.(*fyne.Container)
			// Left side: Account Name
			c.Objects[0].(*widget.Label).SetText(fmt.Sprintf("%s (%s)", acc.Name, acc.Currency))
			// Right side: Balance and button
			hbox := c.Objects[1].(*fyne.Container)
			hbox.Objects[0].(*widget.Label).SetText(fmt.Sprintf("Balance: %.2f", acc.Balance))
			editBtn := hbox.Objects[1].(*widget.Button)
			editBtn.OnTapped = func() {
				showEditLimitsDialog(a, &acc)
			}
		},
	)

	refresh := func() {
		var err error
		accounts, err = a.AccountRepo.GetAllAccounts()
		if err != nil {
			dialog.ShowError(err, a.MainWindow)
		}
		list.Refresh()
	}
	
	a.RefreshTriggers["accounts"] = refresh
	refresh()

	newAccountBtn := widget.NewButton("Create New Account", func() {
		showCreateAccountDialog(a)
	})

	return container.NewBorder(nil, newAccountBtn, nil, nil, container.NewScroll(list))
}

func showCreateAccountDialog(a *app.App) {
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("e.g., Savings Account")
	currencyEntry := widget.NewEntry()
	currencyEntry.SetPlaceHolder("e.g., USD")
	currencyEntry.Text = "USD"
	balanceEntry := widget.NewEntry()
	balanceEntry.SetPlaceHolder("0.00")
	dailyLimitEntry := widget.NewEntry()
	dailyLimitEntry.SetPlaceHolder("0.00")
	monthlyLimitEntry := widget.NewEntry()
	monthlyLimitEntry.SetPlaceHolder("0.00")


	formItems := []*widget.FormItem{
		{Text: "Account Name", Widget: nameEntry, HintText: "Must not be empty"},
		{Text: "Currency", Widget: currencyEntry},
		{Text: "Initial Balance", Widget: balanceEntry},
		{Text: "Daily Spending Limit", Widget: dailyLimitEntry},
		{Text: "Monthly Spending Limit", Widget: monthlyLimitEntry},
	}
	
	dialog.ShowForm("Create New Account", "Create", "Cancel", formItems, func(ok bool) {
		if !ok || nameEntry.Text == "" {
			return
		}

		balance, _ := strconv.ParseFloat(balanceEntry.Text, 64)
		dailyLimit, _ := strconv.ParseFloat(dailyLimitEntry.Text, 64)
		monthlyLimit, _ := strconv.ParseFloat(monthlyLimitEntry.Text, 64)
		
		// Check if user is logged in before creating account
		if a.LoggedInUser == nil {
			dialog.ShowError(fmt.Errorf("user not logged in"), a.MainWindow)
			return
		}

		account := &models.Account{
			UserID:       a.LoggedInUser.ID,
			Name:         nameEntry.Text,
			Currency:     currencyEntry.Text,
			Balance:      balance,
			DailyLimit:   dailyLimit,
			MonthlyLimit: monthlyLimit,
		}

		_, err := a.AccountRepo.CreateAccount(account)
		if err != nil {
			dialog.ShowError(err, a.MainWindow)
			return
		}

		dialog.ShowInformation("Success", "Account created successfully.", a.MainWindow)
		a.RefreshAll()
	}, a.MainWindow)
}

func showEditLimitsDialog(a *app.App, acc *models.Account) {
	dailyLimitEntry := widget.NewEntry()
	dailyLimitEntry.SetText(fmt.Sprintf("%.2f", acc.DailyLimit))
	monthlyLimitEntry := widget.NewEntry()
	monthlyLimitEntry.SetText(fmt.Sprintf("%.2f", acc.MonthlyLimit))
	
	formItems := []*widget.FormItem{
		{Text: "Daily Limit", Widget: dailyLimitEntry},
		{Text: "Monthly Limit", Widget: monthlyLimitEntry},
	}

	dialog.ShowForm(fmt.Sprintf("Edit Limits for %s", acc.Name), "Save", "Cancel", formItems, func(ok bool) {
		if !ok {
			return
		}
		dailyLimit, _ := strconv.ParseFloat(dailyLimitEntry.Text, 64)
		monthlyLimit, _ := strconv.ParseFloat(monthlyLimitEntry.Text, 64)
		
		err := a.AccountRepo.UpdateAccountLimits(acc.ID, dailyLimit, monthlyLimit)
		if err != nil {
			dialog.ShowError(err, a.MainWindow)
			return
		}
		dialog.ShowInformation("Success", "Limits updated successfully", a.MainWindow)
		a.RefreshAll()
	}, a.MainWindow)
}
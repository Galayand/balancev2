// /ui/transactions.go
package ui

import (
	"balance/app"
	"balance/models"
	"encoding/csv"
	"fmt"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func createTransactionsTab(a *app.App) fyne.CanvasObject {
	var accounts []models.Account
	var transactions []models.Transaction
	var selectedAccount *models.Account

	accountSelector := widget.NewSelect([]string{}, func(name string) {
		for i := range accounts {
			if accounts[i].Name == name {
				selectedAccount = &accounts[i]
				break
			}
		}
		// Refresh transactions list when an account is selected
		if a.RefreshTriggers["transactions_list"] != nil {
			a.RefreshTriggers["transactions_list"]()
		}
	})

	transactionList := widget.NewList(
		func() int {
			return len(transactions)
		},
		func() fyne.CanvasObject {
			return container.NewBorder(
				nil, nil,
				widget.NewLabel("Type and Note"),
				widget.NewLabel("Amount and Date"),
			)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			t := transactions[i]
			c := o.(*fyne.Container)

			// Left side: Type and Note
			leftLabel := c.Objects[1].(*widget.Label)
			leftLabel.SetText(fmt.Sprintf("%s: %s", t.Type, t.Note))

			// Right side: Amount and Date
			rightLabel := c.Objects[0].(*widget.Label)
			amountStr := fmt.Sprintf("%.2f", t.Amount)
			if t.Type == "deposit" || t.Type == "receive" {
				amountStr = "+" + amountStr
			} else {
				amountStr = "-" + amountStr
			}
			rightLabel.SetText(fmt.Sprintf("%s (%s)", amountStr, t.Timestamp.Format("2006-01-02")))
		},
	)

	// Add context menu for admin users
	if a.LoggedInUser.Role == "admin" {
		transactionList.CreateItem = func() fyne.CanvasObject {
			item := container.NewBorder(
				nil, nil,
				widget.NewLabel("Type and Note"),
				widget.NewLabel("Amount and Date"),
			)
			// This is a custom list item that can be right-clicked
			return &tappableContainer{Container: item}
		}

		transactionList.UpdateItem = func(id widget.ListItemID, item fyne.CanvasObject) {
			t := transactions[id]
			c := item.(*tappableContainer)

			// Update content
			leftLabel := c.Objects[1].(*widget.Label)
			leftLabel.SetText(fmt.Sprintf("%s: %s", t.Type, t.Note))
			rightLabel := c.Objects[0].(*widget.Label)
			amountStr := fmt.Sprintf("%.2f", t.Amount)
			// color could be set here as well
			rightLabel.SetText(fmt.Sprintf("%s (%s)", amountStr, t.Timestamp.Format("2006-01-02")))

			// Set up the context menu
			c.SecondaryTappable = &customSecondaryTappable{
				callback: func(pe *fyne.PointEvent) {
					menu := fyne.NewMenu("",
						fyne.NewMenuItem("Delete", func() {
							dialog.ShowConfirm("Confirm Delete", "Are you sure you want to delete this transaction?", func(ok bool) {
								if !ok {
									return
								}
								err := a.TransactionRepo.DeleteTransaction(t.ID)
								if err != nil {
									dialog.ShowError(err, a.MainWindow)
									return
								}
								dialog.ShowInformation("Success", "Transaction deleted.", a.MainWindow)
								a.RefreshAll()
							}, a.MainWindow)
						}),
					)
					widget.ShowPopUpMenuAtPosition(menu, fyne.CurrentApp().Driver().CanvasForObject(c), pe.AbsolutePosition)
				},
			}
		}
	}

	// Refresh functions
	refreshAccounts := func() {
		var err error
		accounts, err = a.AccountRepo.GetAllAccounts()
		if err != nil {
			return
		}
		options := make([]string, len(accounts))
		for i, acc := range accounts {
			options[i] = acc.Name
		}
		accountSelector.Options = options
		if len(options) > 0 && selectedAccount == nil {
			accountSelector.SetSelectedIndex(0)
		}
		accountSelector.Refresh()
	}

	refreshTransactions := func() {
		if selectedAccount == nil {
			transactions = nil
		} else {
			var err error
			transactions, err = a.TransactionRepo.GetTransactionsForAccount(selectedAccount.ID)
			if err != nil {
				transactions = nil
			}
		}
		transactionList.Refresh()
	}

	a.RefreshTriggers["transactions_accounts"] = refreshAccounts
	a.RefreshTriggers["transactions_list"] = refreshTransactions
	refreshAccounts()

	// Transaction Buttons (Admin only)
	var transactionButtons fyne.CanvasObject = widget.NewLabel("Select an account to view transactions.")
	if a.LoggedInUser.Role == "admin" {
		depositBtn := widget.NewButton("Deposit", func() {
			if selectedAccount != nil {
				showTransactionDialog(a, "deposit", selectedAccount)
			}
		})
		withdrawBtn := widget.NewButton("Withdraw", func() {
			if selectedAccount != nil {
				showTransactionDialog(a, "withdrawal", selectedAccount)
			}
		})
		sendBtn := widget.NewButton("Send", func() {
			if selectedAccount != nil {
				showSendDialog(a, selectedAccount, accounts)
			}
		})
		exportBtn := widget.NewButtonWithIcon("Export to CSV", theme.DownloadIcon(), func() {
			if selectedAccount == nil {
				dialog.ShowInformation("Export Failed", "Please select an account first.", a.MainWindow)
				return
			}
			showExportDialog(a, selectedAccount.ID, selectedAccount.Name)
		})

		transactionButtons = container.NewVBox(
			container.NewGridWithColumns(3, depositBtn, withdrawBtn, sendBtn),
			exportBtn,
		)
	}

	topContent := container.NewVBox(
		widget.NewLabel("Select Account"),
		accountSelector,
		transactionButtons,
		widget.NewSeparator(),
	)

	return container.NewBorder(topContent, nil, nil, nil, transactionList)
}

// Custom container to handle right-clicks
type tappableContainer struct {
	*fyne.Container
	fyne.Tappable
	fyne.SecondaryTappable
}

func (c *tappableContainer) TappedSecondary(pe *fyne.PointEvent) {
	// Implemented in the list update logic
}

// customSecondaryTappable implements the SecondaryTappable interface
type customSecondaryTappable struct {
	callback func(*fyne.PointEvent)
}

func (c *customSecondaryTappable) TappedSecondary(pe *fyne.PointEvent) {
	if c.callback != nil {
		c.callback(pe)
	}
}

func showTransactionDialog(a *app.App, txType string, acc *models.Account) {
	amountEntry := widget.NewEntry()
	amountEntry.Validator = func(s string) error {
		if _, err := strconv.ParseFloat(s, 64); err != nil {
			return fmt.Errorf("not a valid number")
		}
		return nil
	}

	noteEntry := widget.NewEntry()

	// Proactive Limit Alert
	amountEntry.OnChanged = func(s string) {
		amount, err := strconv.ParseFloat(s, 64)
		if err != nil || (txType != "withdrawal" && txType != "send") {
			return
		}

		now := time.Now()
		startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

		monthlyExpenses, _ := a.TransactionRepo.GetTotalExpensesForPeriod(acc.ID, startOfMonth, now)

		if acc.MonthlyLimit > 0 && (monthlyExpenses+amount) > (acc.MonthlyLimit*0.9) {
			dialog.ShowInformation("Limit Warning",
				fmt.Sprintf("This transaction will bring total monthly spending to %.2f, which is over 90%% of the %.2f limit.",
					monthlyExpenses+amount, acc.MonthlyLimit), a.MainWindow)
		}
		// Daily check would be similar
	}

	formItems := []*widget.FormItem{
		{Text: "Amount", Widget: amountEntry},
		{Text: "Note", Widget: noteEntry},
	}

	dialog.ShowForm(fmt.Sprintf("%s to %s", txType, acc.Name), "Confirm", "Cancel", formItems, func(ok bool) {
		if !ok {
			return
		}
		if err := amountEntry.Validate(); err != nil {
			dialog.ShowError(fmt.Errorf("invalid amount entered"), a.MainWindow)
			return
		}

		amount, _ := strconv.ParseFloat(amountEntry.Text, 64)
		var err error

		if txType == "deposit" {
			err = a.TransactionRepo.PerformDeposit(acc.ID, amount, noteEntry.Text)
		} else {
			if acc.Balance < amount {
				dialog.ShowError(fmt.Errorf("insufficient funds"), a.MainWindow)
				return
			}
			err = a.TransactionRepo.PerformWithdrawal(acc.ID, amount, noteEntry.Text)
		}

		if err != nil {
			dialog.ShowError(err, a.MainWindow)
			return
		}
		dialog.ShowInformation("Success", "Transaction completed successfully.", a.MainWindow)
		a.RefreshAll()
	}, a.MainWindow)
}

func showSendDialog(a *app.App, fromAccount *models.Account, allAccounts []models.Account) {
	amountEntry := widget.NewEntry()
	amountEntry.Validator = func(s string) error {
		if _, err := strconv.ParseFloat(s, 64); err != nil {
			return fmt.Errorf("not a valid number")
		}
		return nil
	}
	noteEntry := widget.NewEntry()

	// Create options for 'to' account, excluding the 'from' account
	toOptions := []string{}
	toAccountMap := make(map[string]int)
	for _, acc := range allAccounts {
		if acc.ID != fromAccount.ID {
			toOptions = append(toOptions, acc.Name)
			toAccountMap[acc.Name] = acc.ID
		}
	}

	if len(toOptions) == 0 {
		dialog.ShowInformation("Send Error", "No other accounts available to send to.", a.MainWindow)
		return
	}

	toAccountSelector := widget.NewSelect(toOptions, nil)
	toAccountSelector.SetSelectedIndex(0)

	formItems := []*widget.FormItem{
		{Text: "To Account", Widget: toAccountSelector},
		{Text: "Amount", Widget: amountEntry},
		{Text: "Note", Widget: noteEntry},
	}

	dialog.ShowForm(fmt.Sprintf("Send from %s", fromAccount.Name), "Confirm Send", "Cancel", formItems, func(ok bool) {
		if !ok {
			return
		}

		if err := amountEntry.Validate(); err != nil {
			dialog.ShowError(fmt.Errorf("invalid amount"), a.MainWindow)
			return
		}
		amount, _ := strconv.ParseFloat(amountEntry.Text, 64)

		if fromAccount.Balance < amount {
			dialog.ShowError(fmt.Errorf("insufficient funds"), a.MainWindow)
			return
		}

		toAccountID := toAccountMap[toAccountSelector.Selected]

		err := a.TransactionRepo.PerformSend(fromAccount.ID, toAccountID, amount, noteEntry.Text)
		if err != nil {
			dialog.ShowError(err, a.MainWindow)
			return
		}

		dialog.ShowInformation("Success", "Funds sent successfully.", a.MainWindow)
		a.RefreshAll()
	}, a.MainWindow)
}

func showExportDialog(a *app.App, accountID int, accountName string) {
	fileSaveDialog := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err != nil || writer == nil {
			return
		}
		defer writer.Close()

		transactions, err := a.TransactionRepo.GetTransactionsForAccount(accountID)
		if err != nil {
			dialog.ShowError(err, a.MainWindow)
			return
		}

		csvWriter := csv.NewWriter(writer)
		defer csvWriter.Flush()

		// Write header
		csvWriter.Write([]string{"ID", "Timestamp", "Type", "Amount", "Note"})

		// Write data
		for _, t := range transactions {
			csvWriter.Write([]string{
				strconv.Itoa(t.ID),
				t.Timestamp.Format(time.RFC3339),
				t.Type,
				fmt.Sprintf("%.2f", t.Amount),
				t.Note,
			})
		}
		dialog.ShowInformation("Success", "Export completed.", a.MainWindow)

	}, a.MainWindow)

	fileSaveDialog.SetFileName(fmt.Sprintf("transactions_%s.csv", accountName))
	fileSaveDialog.SetFilter(storage.NewExtensionFileFilter([]string{".csv"}))
	fileSaveDialog.Show()
}

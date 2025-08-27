// /ui/dashboard.go
package ui

import (
	"balance/app"
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func createDashboardTab(a *app.App) fyne.CanvasObject {
	// Column 1: Accounts Overview
	accountsBox := container.NewVBox(widget.NewLabel("Accounts Overview"))
	
	// Column 2: Recent Activity
	activityBox := container.NewVBox(widget.NewLabel("Recent Activity"))
	
	// Column 3: Monthly Snapshot & Alerts
	snapshotBox := container.NewVBox(widget.NewLabel("Monthly Snapshot & Alerts"))

	// Refresh function to update all dashboard components
	refresh := func() {
		// --- Refresh Accounts (Column 1) ---
		accounts, err := a.AccountRepo.GetAllAccounts()
		if err != nil {
			// Handle error
			return
		}
		accountsBox.Objects = []fyne.CanvasObject{widget.NewLabelWithStyle("Accounts Overview", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})}
		now := time.Now()
		startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		
		for _, acc := range accounts {
			monthlyExpenses, _ := a.TransactionRepo.GetTotalExpensesForPeriod(acc.ID, startOfMonth, now)
			
			var progress float64
			if acc.MonthlyLimit > 0 {
				progress = monthlyExpenses / acc.MonthlyLimit
			}

			progressBar := widget.NewProgressBar()
			progressBar.SetValue(progress)

			card := widget.NewCard(acc.Name,
				fmt.Sprintf("Balance: %.2f %s", acc.Balance, acc.Currency),
				container.NewVBox(
					widget.NewLabel(fmt.Sprintf("Monthly Limit: %.2f", acc.MonthlyLimit)),
					progressBar,
				),
			)
			accountsBox.Add(card)
		}
		accountsBox.Refresh()

		// --- Refresh Recent Activity (Column 2) ---
		transactions, err := a.TransactionRepo.GetRecentTransactions(10)
		if err != nil {
			return
		}
		activityBox.Objects = []fyne.CanvasObject{widget.NewLabelWithStyle("Recent Activity", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})}
		
		accountNameCache := make(map[int]string)

		for _, t := range transactions {
			accName, ok := accountNameCache[t.AccountID]
			if !ok {
				acc, _ := a.AccountRepo.GetAccountByID(t.AccountID)
				if acc != nil {
					accName = acc.Name
					accountNameCache[t.AccountID] = accName
				}
			}

			var amountText *canvas.Text
			if t.Type == "deposit" || t.Type == "receive" {
				amountText = canvas.NewText(fmt.Sprintf("+%.2f", t.Amount), color.NRGBA{R: 0, G: 150, B: 0, A: 255})
			} else {
				amountText = canvas.NewText(fmt.Sprintf("-%.2f", t.Amount), color.NRGBA{R: 200, G: 0, B: 0, A: 255})
			}
			amountText.TextStyle.Bold = true

			card := widget.NewCard(
				accName,
				t.Timestamp.Format("2006-01-02 15:04"),
				container.NewBorder(nil, nil, widget.NewLabel(t.Note), amountText),
			)
			activityBox.Add(card)
		}
		activityBox.Refresh()

		// --- Refresh Snapshot & Alerts (Column 3) ---
		snapshotBox.Objects = []fyne.CanvasObject{widget.NewLabelWithStyle("Monthly Snapshot & Alerts", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})}
		endOfMonth := startOfMonth.AddDate(0, 1, -1)
		income, expenses, _ := a.TransactionRepo.GetMonthlyFlow(startOfMonth, endOfMonth)
		netFlow := income - expenses
		
		netFlowColor := color.NRGBA{R: 0, G: 150, B: 0, A: 255}
		if netFlow < 0 {
			netFlowColor = color.NRGBA{R: 200, G: 0, B: 0, A: 255}
		}

		snapshotCard := widget.NewCard("Current Month", "", container.NewVBox(
			widget.NewLabel(fmt.Sprintf("Total Income: %.2f", income)),
			widget.NewLabel(fmt.Sprintf("Total Expenses: %.2f", expenses)),
			container.NewHBox(
				widget.NewLabel("Net Flow:"),
				canvas.NewText(fmt.Sprintf("%.2f", netFlow), netFlowColor),
			),
		))
		snapshotBox.Add(snapshotCard)
		
		// Check for alerts
		alertContainer := container.NewVBox()
		for _, acc := range accounts {
			if acc.MonthlyLimit > 0 {
				monthlyExpenses, _ := a.TransactionRepo.GetTotalExpensesForPeriod(acc.ID, startOfMonth, now)
				if (monthlyExpenses / acc.MonthlyLimit) > 0.8 {
					alertLabel := widget.NewLabel(fmt.Sprintf("⚠️ '%s' is approaching its monthly limit.", acc.Name))
					alertContainer.Add(alertLabel)
				}
			}
			// Daily limit check can be added similarly
		}
		if len(alertContainer.Objects) > 0 {
			alertCard := widget.NewCard("Alerts", "", alertContainer)
			snapshotBox.Add(alertCard)
		}

		snapshotBox.Refresh()
	}

	// Register the refresh function
	a.RefreshTriggers["dashboard"] = refresh

	// Initial load
	refresh()

	layout := container.NewHBox(
		container.NewScroll(accountsBox),
		container.NewScroll(activityBox),
		container.NewScroll(snapshotBox),
	)
	return layout
}
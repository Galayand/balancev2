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
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func createDashboardTab(a *app.App) fyne.CanvasObject {
	// Create loading indicators
	accountsLoading := widget.NewProgressBarInfinite()
	activityLoading := widget.NewProgressBarInfinite()
	snapshotLoading := widget.NewProgressBarInfinite()
	
	accountsLoading.Hide()
	activityLoading.Hide()
	snapshotLoading.Hide()

	// Column 1: Accounts Overview with improved styling
	accountsHeader := widget.NewLabelWithStyle("💰 Accounts Overview", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	accountsHeader.TextStyle.Bold = true
	accountsBox := container.NewVBox(accountsHeader)
	
	// Column 2: Recent Activity with improved styling
	activityHeader := widget.NewLabelWithStyle("📊 Recent Activity", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	activityBox := container.NewVBox(activityHeader)
	
	// Column 3: Monthly Snapshot & Alerts with improved styling
	snapshotHeader := widget.NewLabelWithStyle("📈 Monthly Snapshot", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	snapshotBox := container.NewVBox(snapshotHeader)

	// Error labels
	accountsError := widget.NewLabel("")
	accountsError.Hide()
	activityError := widget.NewLabel("")
	activityError.Hide()
	snapshotError := widget.NewLabel("")
	snapshotError.Hide()

	// Refresh function to update all dashboard components with better error handling
	refresh := func() {
		// --- Refresh Accounts (Column 1) ---
		accountsLoading.Show()
		accountsError.Hide()
		accountsBox.Objects = []fyne.CanvasObject{accountsHeader, accountsLoading}
		accountsBox.Refresh()

		go func() {
			accounts, err := a.AccountRepo.GetAllAccounts()
			accountsLoading.Hide()
			
			if err != nil {
				accountsError.SetText(fmt.Sprintf("Error loading accounts: %v", err))
				accountsError.Show()
				accountsBox.Objects = []fyne.CanvasObject{accountsHeader, accountsError}
				accountsBox.Refresh()
				return
			}

			accountsBox.Objects = []fyne.CanvasObject{accountsHeader}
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
				
				// Color progress bar based on usage
				if progress > 0.8 {
					progressBar.SetValue(1.0) // Show full red when over 80%
				}

				balanceColor := color.NRGBA{R: 0, G: 150, B: 0, A: 255} // Green for positive
				if acc.Balance < 0 {
					balanceColor = color.NRGBA{R: 200, G: 0, B: 0, A: 255} // Red for negative
				}

				balanceText := canvas.NewText(fmt.Sprintf("%.2f %s", acc.Balance, acc.Currency), balanceColor)
				balanceText.TextStyle.Bold = true

				card := widget.NewCard(acc.Name, "",
					container.NewVBox(
						balanceText,
						widget.NewLabel(fmt.Sprintf("Monthly Limit: %.2f", acc.MonthlyLimit)),
						progressBar,
						widget.NewLabel(fmt.Sprintf("Spent: %.2f / %.2f", monthlyExpenses, acc.MonthlyLimit)),
					),
				)
				card.Resize(fyne.NewSize(300, 120)) // Consistent card size
				accountsBox.Add(card)
			}
			
			if len(accounts) == 0 {
				accountsBox.Add(widget.NewLabel("No accounts found"))
			}
			
			accountsBox.Refresh()
		}()

		// --- Refresh Recent Activity (Column 2) ---
		activityLoading.Show()
		activityError.Hide()
		activityBox.Objects = []fyne.CanvasObject{activityHeader, activityLoading}
		activityBox.Refresh()

		go func() {
			transactions, err := a.TransactionRepo.GetRecentTransactions(10)
			activityLoading.Hide()
			
			if err != nil {
				activityError.SetText(fmt.Sprintf("Error loading transactions: %v", err))
				activityError.Show()
				activityBox.Objects = []fyne.CanvasObject{activityHeader, activityError}
				activityBox.Refresh()
				return
			}

			activityBox.Objects = []fyne.CanvasObject{activityHeader}
			
			accountNameCache := make(map[int]string)

			for _, t := range transactions {
				accName, ok := accountNameCache[t.AccountID]
				if !ok {
					acc, _ := a.AccountRepo.GetAccountByID(t.AccountID)
					if acc != nil {
						accName = acc.Name
						accountNameCache[t.AccountID] = accName
					} else {
						accName = "Unknown Account"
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
					t.Timestamp.Format("Jan 2, 15:04"),
					container.NewVBox(
						container.NewHBox(
							widget.NewIcon(theme.DocumentIcon()),
							widget.NewLabel(t.Note),
							layout.NewSpacer(),
							amountText,
						),
					),
				)
				activityBox.Add(card)
			}
			
			if len(transactions) == 0 {
				activityBox.Add(widget.NewLabel("No recent transactions"))
			}
			
			activityBox.Refresh()
		}()

		// --- Refresh Snapshot & Alerts (Column 3) ---
		snapshotLoading.Show()
		snapshotError.Hide()
		snapshotBox.Objects = []fyne.CanvasObject{snapshotHeader, snapshotLoading}
		snapshotBox.Refresh()

		go func() {
			now := time.Now()
			startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
			endOfMonth := startOfMonth.AddDate(0, 1, -1)
			
			income, expenses, err := a.TransactionRepo.GetMonthlyFlow(startOfMonth, endOfMonth)
			snapshotLoading.Hide()
			
			if err != nil {
				snapshotError.SetText(fmt.Sprintf("Error loading snapshot: %v", err))
				snapshotError.Show()
				snapshotBox.Objects = []fyne.CanvasObject{snapshotHeader, snapshotError}
				snapshotBox.Refresh()
				return
			}

			snapshotBox.Objects = []fyne.CanvasObject{snapshotHeader}
			netFlow := income - expenses
			
			netFlowColor := color.NRGBA{R: 0, G: 150, B: 0, A: 255}
			if netFlow < 0 {
				netFlowColor = color.NRGBA{R: 200, G: 0, B: 0, A: 255}
			}

			snapshotCard := widget.NewCard("Current Month", "", container.NewVBox(
				widget.NewLabel(fmt.Sprintf("💰 Income: %.2f", income)),
				widget.NewLabel(fmt.Sprintf("💸 Expenses: %.2f", expenses)),
				container.NewHBox(
					widget.NewLabel("📊 Net Flow:"),
					canvas.NewText(fmt.Sprintf("%.2f", netFlow), netFlowColor),
				),
			))
			snapshotBox.Add(snapshotCard)
			
			// Check for alerts
			accounts, _ := a.AccountRepo.GetAllAccounts()
			alertContainer := container.NewVBox()
			for _, acc := range accounts {
				if acc.MonthlyLimit > 0 {
					monthlyExpenses, _ := a.TransactionRepo.GetTotalExpensesForPeriod(acc.ID, startOfMonth, now)
					progress := monthlyExpenses / acc.MonthlyLimit
					if progress > 0.8 {
						alertLabel := widget.NewLabel(fmt.Sprintf("⚠️ %s: %.0f%% of limit used", acc.Name, progress*100))
						alertLabel.TextStyle.Bold = true
						alertContainer.Add(alertLabel)
					}
				}
			}
			
			if len(alertContainer.Objects) > 0 {
				alertCard := widget.NewCard("🚨 Alerts", "", alertContainer)
				snapshotBox.Add(alertCard)
			} else {
				snapshotBox.Add(widget.NewLabel("✅ No alerts"))
			}

			snapshotBox.Refresh()
		}()
	}

	// Register the refresh function
	a.RefreshTriggers["dashboard"] = refresh

	// Initial load
	refresh()

	// Improved layout with better spacing and responsive design
	accountsColumn := container.NewBorder(nil, nil, nil, nil, 
		container.NewVScroll(container.NewPadded(accountsBox)))
	activityColumn := container.NewBorder(nil, nil, nil, nil, 
		container.NewVScroll(container.NewPadded(activityBox)))
	snapshotColumn := container.NewBorder(nil, nil, nil, nil, 
		container.NewVScroll(container.NewPadded(snapshotBox)))

	layout := container.NewHBox(
		container.NewPadded(accountsColumn),
		container.NewPadded(activityColumn),
		container.NewPadded(snapshotColumn),
	)
	
	return container.NewPadded(layout)
}

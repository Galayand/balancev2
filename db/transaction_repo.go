// /db/transaction_repo.go
package db

import (
	"database/sql"
	"balance/models"
	"time"
)

type TransactionRepository struct {
	DB *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{DB: db}
}

// GetRecentTransactions gets the last N transactions across all accounts.
func (r *TransactionRepository) GetRecentTransactions(limit int) ([]models.Transaction, error) {
	rows, err := r.DB.Query("SELECT id, account_id, type, amount, note, timestamp FROM transactions ORDER BY timestamp DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(&t.ID, &t.AccountID, &t.Type, &t.Amount, &t.Note, &t.Timestamp); err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}
	return transactions, nil
}

// GetTransactionsForAccount gets all transactions for a specific account.
func (r *TransactionRepository) GetTransactionsForAccount(accountID int) ([]models.Transaction, error) {
	rows, err := r.DB.Query("SELECT id, account_id, type, amount, note, timestamp FROM transactions WHERE account_id = ? ORDER BY timestamp DESC", accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(&t.ID, &t.AccountID, &t.Type, &t.Amount, &t.Note, &t.Timestamp); err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}
	return transactions, nil
}

// GetTotalExpensesForPeriod gets the total expenses for an account in a given period.
func (r *TransactionRepository) GetTotalExpensesForPeriod(accountID int, start, end time.Time) (float64, error) {
	var total float64
	row := r.DB.QueryRow("SELECT SUM(amount) FROM transactions WHERE account_id = ? AND type IN ('withdrawal', 'send') AND timestamp BETWEEN ? AND ?", accountID, start, end)
	err := row.Scan(&total)
	if err == sql.ErrNoRows || total < 0 { // Scan can return nil for total
		return 0, nil
	}
	return total, err
}

// GetMonthlyFlow gets total income and expenses for the current month across all accounts.
func (r *TransactionRepository) GetMonthlyFlow(start, end time.Time) (income, expenses float64, err error) {
	row := r.DB.QueryRow(`
        SELECT
            SUM(CASE WHEN type IN ('deposit', 'receive') THEN amount ELSE 0 END) as income,
            SUM(CASE WHEN type IN ('withdrawal', 'send') THEN amount ELSE 0 END) as expenses
        FROM transactions WHERE timestamp BETWEEN ? AND ?`, start, end)

	err = row.Scan(&income, &expenses)
	if err == sql.ErrNoRows {
		return 0, 0, nil
	}
	return income, expenses, err
}

// PerformDeposit adds a deposit transaction and updates the account balance.
func (r *TransactionRepository) PerformDeposit(accountID int, amount float64, note string) error {
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec("INSERT INTO transactions (account_id, type, amount, note) VALUES (?, ?, ?, ?)", accountID, "deposit", amount, note)
	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec("UPDATE accounts SET balance = balance + ? WHERE id = ?", amount, accountID)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

// PerformWithdrawal adds a withdrawal transaction and updates the account balance.
func (r *TransactionRepository) PerformWithdrawal(accountID int, amount float64, note string) error {
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec("INSERT INTO transactions (account_id, type, amount, note) VALUES (?, ?, ?, ?)", accountID, "withdrawal", amount, note)
	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec("UPDATE accounts SET balance = balance - ? WHERE id = ?", amount, accountID)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

// PerformSend atomically transfers funds between two accounts.
func (r *TransactionRepository) PerformSend(fromAccountID, toAccountID int, amount float64, note string) error {
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}

	// Debit from source account
	_, err = tx.Exec("INSERT INTO transactions (account_id, type, amount, note) VALUES (?, ?, ?, ?)", fromAccountID, "send", amount, note)
	if err != nil {
		tx.Rollback()
		return err
	}
	_, err = tx.Exec("UPDATE accounts SET balance = balance - ? WHERE id = ?", amount, fromAccountID)
	if err != nil {
		tx.Rollback()
		return err
	}

	// Credit to destination account
	_, err = tx.Exec("INSERT INTO transactions (account_id, type, amount, note) VALUES (?, ?, ?, ?)", toAccountID, "receive", amount, note)
	if err != nil {
		tx.Rollback()
		return err
	}
	_, err = tx.Exec("UPDATE accounts SET balance = balance + ? WHERE id = ?", amount, toAccountID)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}


// DeleteTransaction removes a transaction and recalculates the account balance.
func (r *TransactionRepository) DeleteTransaction(transactionID int) error {
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}

	// Get transaction details before deleting
	var t models.Transaction
	row := tx.QueryRow("SELECT account_id, type, amount FROM transactions WHERE id = ?", transactionID)
	if err := row.Scan(&t.AccountID, &t.Type, &t.Amount); err != nil {
		tx.Rollback()
		return err
	}

	// Delete the transaction
	_, err = tx.Exec("DELETE FROM transactions WHERE id = ?", transactionID)
	if err != nil {
		tx.Rollback()
		return err
	}

	// Adjust account balance
	var balanceAdjustment float64
	switch t.Type {
	case "deposit", "receive":
		balanceAdjustment = -t.Amount
	case "withdrawal", "send":
		balanceAdjustment = t.Amount
	}

	_, err = tx.Exec("UPDATE accounts SET balance = balance + ? WHERE id = ?", balanceAdjustment, t.AccountID)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}
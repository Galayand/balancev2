// /db/account_repo.go
package db

import (
	"database/sql"
	"balance/models"
)

type AccountRepository struct {
	DB *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{DB: db}
}

func (r *AccountRepository) CreateAccount(acc *models.Account) (int64, error) {
	tx, err := r.DB.Begin()
	if err != nil {
		return 0, err
	}

	result, err := tx.Exec("INSERT INTO accounts (user_id, name, currency, balance, daily_limit, monthly_limit) VALUES (?, ?, ?, ?, ?, ?)",
		acc.UserID, acc.Name, acc.Currency, acc.Balance, acc.DailyLimit, acc.MonthlyLimit)
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	accountID, err := result.LastInsertId()
	if err != nil {
		tx.Rollback()
		return 0, err
	}

	// Create initial deposit transaction
	if acc.Balance > 0 {
		_, err = tx.Exec("INSERT INTO transactions (account_id, type, amount, note) VALUES (?, ?, ?, ?)",
			accountID, "deposit", acc.Balance, "Initial Balance")
		if err != nil {
			tx.Rollback()
			return 0, err
		}
	}

	return accountID, tx.Commit()
}

func (r *AccountRepository) GetAllAccounts() ([]models.Account, error) {
	rows, err := r.DB.Query("SELECT id, user_id, name, currency, balance, daily_limit, monthly_limit FROM accounts")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []models.Account
	for rows.Next() {
		var acc models.Account
		if err := rows.Scan(&acc.ID, &acc.UserID, &acc.Name, &acc.Currency, &acc.Balance, &acc.DailyLimit, &acc.MonthlyLimit); err != nil {
			return nil, err
		}
		accounts = append(accounts, acc)
	}
	return accounts, nil
}

func (r *AccountRepository) GetAccountByID(id int) (*models.Account, error) {
	row := r.DB.QueryRow("SELECT id, user_id, name, currency, balance, daily_limit, monthly_limit FROM accounts WHERE id = ?", id)
	acc := &models.Account{}
	err := row.Scan(&acc.ID, &acc.UserID, &acc.Name, &acc.Currency, &acc.Balance, &acc.DailyLimit, &acc.MonthlyLimit)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return acc, err
}

func (r *AccountRepository) UpdateAccountBalance(accountID int, newBalance float64) error {
	_, err := r.DB.Exec("UPDATE accounts SET balance = ? WHERE id = ?", newBalance, accountID)
	return err
}

func (r *AccountRepository) UpdateAccountLimits(accountID int, dailyLimit, monthlyLimit float64) error {
	_, err := r.DB.Exec("UPDATE accounts SET daily_limit = ?, monthly_limit = ? WHERE id = ?", dailyLimit, monthlyLimit, accountID)
	return err
}

func (r *AccountRepository) DeleteAccount(accountID int) error {
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}

	// Delete associated transactions first
	_, err = tx.Exec("DELETE FROM transactions WHERE account_id = ?", accountID)
	if err != nil {
		tx.Rollback()
		return err
	}

	// Delete the account
	_, err = tx.Exec("DELETE FROM accounts WHERE id = ?", accountID)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}
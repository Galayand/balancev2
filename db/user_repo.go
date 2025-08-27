// /db/user_repo.go
package db

import (
	"database/sql"
	"balance/models"
)

type UserRepository struct {
	DB *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (r *UserRepository) CreateUser(user *models.User) (int64, error) {
	result, err := r.DB.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, ?)", user.Username, user.Password, user.Role)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *UserRepository) GetUserByUsername(username string) (*models.User, error) {
	row := r.DB.QueryRow("SELECT id, username, password, role FROM users WHERE username = ?", username)
	user := &models.User{}
	err := row.Scan(&user.ID, &user.Username, &user.Password, &user.Role)
	if err == sql.ErrNoRows {
		return nil, nil // User not found is not an error here
	}
	return user, err
}

func (r *UserRepository) GetAllUsers() ([]models.User, error) {
	rows, err := r.DB.Query("SELECT id, username, role FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Username, &user.Role); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (r *UserRepository) UpdateUserPassword(userID int, newHashedPassword string) error {
	_, err := r.DB.Exec("UPDATE users SET password = ? WHERE id = ?", newHashedPassword, userID)
	return err
}

func (r *UserRepository) DeleteUser(userID int) error {
	// For simplicity, we are not handling orphaned accounts. In a real app, you would.
	_, err := r.DB.Exec("DELETE FROM users WHERE id = ?", userID)
	return err
}
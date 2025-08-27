// /auth/auth.go
package auth

import (
	"balance/models"
	"balance/utils"
	"fmt"
)

type UserRepository interface {
	GetUserByUsername(username string) (*models.User, error)
	CreateUser(user *models.User) (int64, error)
	GetAllUsers() ([]models.User, error)
}

func RegisterUser(userRepo UserRepository, username, password, role string) (*models.User, error) {
	existingUser, err := userRepo.GetUserByUsername(username)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, fmt.Errorf("username '%s' already exists", username)
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Username: username,
		Password: hashedPassword,
		Role:     role,
	}

	id, err := userRepo.CreateUser(user)
	if err != nil {
		return nil, err
	}
	user.ID = int(id)
	return user, nil
}

func AuthenticateUser(userRepo UserRepository, username, password string) (*models.User, error) {
	user, err := userRepo.GetUserByUsername(username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	if !utils.CheckPasswordHash(password, user.Password) {
		return nil, fmt.Errorf("invalid credentials")
	}

	return user, nil
}

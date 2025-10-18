package user

import (
	"ecommerce/domain"
	userHandler "ecommerce/rest/handlers/user"
)

// external dependency will be kept here

type Service interface {
	userHandler.Service
}

type UserRepo interface {
	Create(p domain.User) (*domain.User, error)
	Find(email, pass string) (*domain.User, error)
	// List() ([]*User, error)
	// Update(p User) (*User, error)
	// Delete(userID int) error
}

package db

import (
	"forum/internal/models"
	"forum/internal/pwdhash"
)

func Seed(db *models.DB) error {
	pwd, err := pwdhash.HashPassword("rizzlergyatt")
	if err != nil {
		return err
	}
	admin := models.User{
		Name:     "Maddie",
		Email:    "admin@example.com",
		Password: pwd,
	}
	_, err = db.Create(admin)
	return err
}

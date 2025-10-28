package db

import (
	"fmt"
	"forum/internal/models"
	"os"
)

const seedSQL = "seed.sql"

func Seed(db *models.DB) error {
	data, err := os.ReadFile(seedSQL)
	if err != nil {
		return fmt.Errorf("error seeding database: %w", err)
	}
	_, err = db.Exec(string(data))
	return err
}

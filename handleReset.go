package main

import (
	"context"
	"fmt"
)

func handleReset(s *state, c command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return fmt.Errorf("error while trying to reset the database: %w", err)
	}
	fmt.Println("The database has been reseted!")
	return nil
}

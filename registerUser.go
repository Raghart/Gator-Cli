package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Raghart/Gator-Cli/internal/database"
	"github.com/google/uuid"
)

func handleRegister(s *state, cmd command) error {
	if len(cmd.argumments) == 0 {
		return errors.New("usage error: register <name>")
	}

	newUser := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.argumments[0],
	}

	user, err := s.db.CreateUser(context.Background(), newUser)
	if err != nil {
		return fmt.Errorf("error while trying to register the user: %w", err)
	}

	err = s.cfg.SetUser(user.Name)
	if err != nil {
		return fmt.Errorf("there was a problem while setting the user: %w", err)
	}

	createdUserStr := fmt.Sprintf("the user %s was added to the DB!", user.Name)
	fmt.Println(createdUserStr)
	fmt.Println(user)
	return nil
}

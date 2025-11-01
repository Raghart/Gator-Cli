package main

import (
	"context"
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.argumments) == 0 {
		return fmt.Errorf("the login handler expects 1 arg: 'the username'")
	}

	user, err := s.db.GetUser(context.Background(), cmd.argumments[0])

	if err != nil {
		return fmt.Errorf("there was a problem while trying to retrieve the user: %w", err)
	}
	err = s.cfg.SetUser(user.Name)
	if err != nil {
		return fmt.Errorf("error while setting up the user: %w", err)
	}

	commandAdded := fmt.Sprintf("The user %s has been set!", user.Name)
	fmt.Println(commandAdded)
	return nil
}

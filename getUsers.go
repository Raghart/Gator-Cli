package main

import (
	"context"
	"fmt"
)

func getUsers(s *state, c command) error {
	userList, err := s.db.GetUsers(context.Background())

	if err != nil {
		return fmt.Errorf("there was a problem while trying to get the users: %w", err)
	}

	for _, user := range userList {
		if user.Name == s.cfg.Current_user_name {
			currentStr := fmt.Sprintf("* %s (current)", user.Name)
			fmt.Println(currentStr)
		} else {
			userStr := fmt.Sprintf("* %s", user.Name)
			fmt.Println(userStr)
		}
	}

	return nil
}

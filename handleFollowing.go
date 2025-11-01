package main

import (
	"context"
	"fmt"
)

func handleFollowing(s *state, c command) error {
	feedUserList, err := s.db.GetFeedFollowsForUser(context.Background(), s.cfg.Current_user_name)
	if err != nil {
		return fmt.Errorf("there was an error while trying to get the follow list: %w", err)
	}

	if len(feedUserList) == 0 {
		fmt.Println("- There is no feed followed yet, start following with follow <url>")
	} else {
		userStr := fmt.Sprintf("the user %s follows these feeds:", feedUserList[0].UserName)
		fmt.Println(userStr)

		for _, feed := range feedUserList {
			feedStr := fmt.Sprintf("- %s", feed.Name)
			fmt.Println(feedStr)
		}
	}
	return nil
}

package main

import (
	"context"
	"fmt"
)

func handleGetFeeds(s *state, c command) error {
	feedList, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("there was an error while trying to get the feeds: %w", err)
	}
	for _, feed := range feedList {
		feedNameStr := fmt.Sprintf("\nName: %s", feed.Feedname)
		feedUrlStr := fmt.Sprintf("Url: %s", feed.Feedurl)
		feedUserStr := fmt.Sprintf("User: %s\n", feed.Username)

		fmt.Println(feedNameStr)
		fmt.Println(feedUrlStr)
		fmt.Println(feedUserStr)
	}
	return nil
}

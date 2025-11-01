package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/Raghart/Gator-Cli/internal/database"
)

func handleUnfollowFeed(s *state, c command, user database.User) error {
	if len(c.argumments) != 1 {
		return errors.New("usage error: unfollow <url>")
	}

	feedData, err := s.db.GetFeedData(context.Background(), c.argumments[0])

	if err != nil {
		return fmt.Errorf("problem while retrieving the feed data: %w", err)
	}

	unfollowIds := database.UnfollowFeedParams{
		UserID: user.ID,
		FeedID: feedData.ID,
	}

	_, err = s.db.UnfollowFeed(context.Background(), unfollowIds)
	if err != nil {
		return fmt.Errorf("there was a problem while trying to unfollow the feed: %w", err)
	}

	unfollowStr := fmt.Sprintf("the user %s has unfollowed %s!", user.Name, feedData.Name)
	fmt.Println(unfollowStr)
	return nil
}

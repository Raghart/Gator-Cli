package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Raghart/Gator-Cli/internal/database"
	"github.com/google/uuid"
)

func handleFollowFeed(s *state, c command, user database.User) error {
	if len(c.argumments) != 1 {
		return errors.New("usage error: follow <url>")
	}

	feed, err := s.db.GetFeedData(context.Background(), c.argumments[0])

	if err != nil {
		return fmt.Errorf("there was an error while retrieving the feed: %w", err)
	}

	newFeedFollow := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	feedFollows, err := s.db.CreateFeedFollow(context.Background(), newFeedFollow)

	if err != nil {
		return fmt.Errorf("there was a problem while creting the follow: %w", err)
	}
	newFollowStr := fmt.Sprintf("%s now follows the Feed: %s", feedFollows.UserName, feedFollows.FeedName)
	fmt.Println(newFollowStr)
	return nil
}

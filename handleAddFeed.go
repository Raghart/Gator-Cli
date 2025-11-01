package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Raghart/Gator-Cli/internal/database"
	"github.com/google/uuid"
)

func handleAddFeed(s *state, c command, user database.User) error {
	if len(c.argumments) != 2 {
		return errors.New("usage error: addfeed <feed Name> <feed Url>")
	}

	newFeed := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      c.argumments[0],
		Url:       c.argumments[1],
		UserID:    user.ID,
	}

	createdFeed, err := s.db.CreateFeed(context.Background(), newFeed)

	if err != nil {
		return fmt.Errorf("error trying to create the feed: %w", err)
	}

	newFeedFollow := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    createdFeed.ID,
	}

	_, err = s.db.CreateFeedFollow(context.Background(), newFeedFollow)

	if err != nil {
		return fmt.Errorf("there was a problem while adding the follow for the feed: %w", err)
	}

	fmt.Println("the feed was added to the DB!")
	fmt.Println(createdFeed)
	return nil
}

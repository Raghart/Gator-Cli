package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/Raghart/Gator-Cli/internal/database"
)

func handleBrowsePosts(s *state, cmd command, user database.User) error {
	if len(cmd.argumments) > 1 {
		return errors.New("usage error: browse <postNumber>")
	}
	searchLimit := 2
	if len(cmd.argumments) == 1 {
		result, err := strconv.Atoi(cmd.argumments[0])
		if err != nil {
			return fmt.Errorf("invalid string number: %w", err)
		}
		searchLimit = result
	}

	userParams := database.GetUserPostsParams{
		UserID: user.ID,
		Limit:  int32(searchLimit),
	}

	userPosts, err := s.db.GetUserPosts(context.Background(), userParams)

	if err != nil {
		return fmt.Errorf("there was a problem while trying to fetch the posts: %w", err)
	}

	for _, userPost := range userPosts {
		postTitle := fmt.Sprintf("Post Title: %s", userPost.Title)
		postDescription := fmt.Sprintf("Post information: %s", userPost.Description)
		fmt.Println(postTitle)
		fmt.Println(postDescription)
	}

	return nil
}

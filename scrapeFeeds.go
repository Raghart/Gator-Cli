package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Raghart/Gator-Cli/internal/database"
	"github.com/google/uuid"
)

func scrapeFeeds(s *state) {
	feed, err := s.db.GetNextFeedFetch(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	feedMarked, err := s.db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		log.Fatal(err)
	}

	feedInfo, err := fetchFeed(context.Background(), feedMarked.Url)

	if err != nil {
		log.Fatal(err)
	}

	for _, feedItem := range feedInfo.Channel.Item {
		publishedAt := sql.NullTime{}

		if t, err := time.Parse(time.RFC1123Z, feedItem.PubDate); err == nil {
			publishedAt = sql.NullTime{
				Time:  t,
				Valid: true,
			}
		}
		newPost := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Title:       feedItem.Title,
			Url:         feedItem.Link,
			Description: feedItem.Description,
			PublishedAt: publishedAt,
			FeedID:      feed.ID,
		}

		_, err := s.db.CreatePost(context.Background(), newPost)

		if err != nil {
			if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				continue
			}
			log.Printf("Log fail: %v", err)
			continue
		}
	}
	createdPostStr := fmt.Sprintf("Feeds of %s has been added to the database,  %v has been processed to the database!", feedInfo.Channel.Title, len(feedInfo.Channel.Item))
	fmt.Println(createdPostStr)
}

package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
)

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("there was a problem while trying to create the req: %w", err)
	}
	client := &http.Client{}
	req.Header.Set("User-Agent", "gator")
	res, err := client.Do(req)

	if err != nil {
		return nil, fmt.Errorf("there was a problem while fetching the res: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode > 299 {
		return nil, fmt.Errorf("status code error: %s", res.Status)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("there was a problem while trying to parse the res: %w", err)
	}

	var feedNews RSSFeed

	if err := xml.Unmarshal(data, &feedNews); err != nil {
		return &feedNews, fmt.Errorf("there was a problem while trying to unmarshal the data: %w", err)
	}
	cleanedFeed := cleanFeed(&feedNews)
	return cleanedFeed, nil
}

func cleanFeed(feedNews *RSSFeed) *RSSFeed {
	feedNews.Channel.Title = html.UnescapeString(feedNews.Channel.Title)
	feedNews.Channel.Description = html.UnescapeString(feedNews.Channel.Description)
	for _, feedItem := range feedNews.Channel.Item {
		feedItem.Title = html.UnescapeString(feedItem.Title)
		feedItem.Description = html.UnescapeString(feedItem.Description)
	}
	return feedNews
}

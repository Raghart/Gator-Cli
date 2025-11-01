package main

import (
	"errors"
	"fmt"
	"time"
)

func handleAgg(s *state, c command) error {
	if len(c.argumments) != 1 {
		return errors.New("usage error: agg <time_between_reqs>")
	}

	timeBetweenRequests, err := time.ParseDuration(c.argumments[0])

	if err != nil {
		return fmt.Errorf("there was a problem while trying to parse the time: %w", err)
	}

	timeStr := fmt.Sprintf("Collecting feeds every %v", timeBetweenRequests)
	fmt.Println(timeStr)

	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

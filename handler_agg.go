package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/oeliteo/gator/internal/database"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("The '%v' command requires one positional argument: time between requests\n", cmd.name)
	}
	timeBetweenReqs, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}

	fmt.Printf("Beginning Aggregation... Collecting Feeds Every %v\n", timeBetweenReqs)
	ticker := time.NewTicker(timeBetweenReqs)

	for ; ; <-ticker.C {
		err := scrapeFeeds(s)
		if err != nil {
			return err
		}
	}
	return nil
}

func scrapeFeeds(s *state) error {
	ctx := context.Background()
	nextFeed, err := s.db.GetNextFeedToFetch(ctx)
	if err != nil {
		return err
	}

	err = s.db.MarkFeedFetched(ctx, nextFeed.ID)

	if err != nil {
		return err
	}

	feed, err := fetchFeed(ctx, nextFeed.Url)

	if err != nil {
		return err
	}

	for _, item := range feed.Channel.Item {
		description := sql.NullString{}
		if item.Description != "" {
			description.String = item.Description
			description.Valid = true
		}

		pubDate := sql.NullTime{}
		if item.PubDate != "" {
			layouts := []string{
				time.RFC1123Z,
				time.RFC1123,
				time.RFC3339,
				time.RFC822Z,
				time.RFC822,
				time.RFC3339Nano,
				time.RFC850,
			}

			for _, layout := range layouts {
				pubTime, err := time.Parse(layout, item.PubDate)
				if err != nil {
					continue
				} else {
					pubDate.Time = pubTime
					pubDate.Valid = true
					break
				}
			}
			if !pubDate.Valid {
				fmt.Printf("failed to parse publication date string: %v\n", item.PubDate)
			}
		}

		postArgs := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: description,
			PublishedAt: pubDate,
			FeedID:      nextFeed.ID,
		}

		_, err = s.db.CreatePost(ctx, postArgs)
		if err != nil {
			var pqErr *pq.Error
			if errors.As(err, &pqErr) {
				if pqErr.Code == "23505" {
					continue
				} else {
					fmt.Printf("%v\n", err)
				}
			} else {
				fmt.Printf("%v\n", err)
			}
		}
	}

	return nil
}

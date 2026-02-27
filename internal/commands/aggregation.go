package commands

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/recturtle/gator/internal/database"
	"github.com/recturtle/gator/internal/rss"
	"github.com/recturtle/gator/internal/state"
)

func handlerAgg(s *state.State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return errors.New("must provide a time between seconds: 5s, 1m, 1h, etc.")
	}

	duration, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("parsing time: %w", err)
	}

	fmt.Println("Collecting feeds every", duration)

	ticker := time.NewTicker(duration)
	for ; ; <-ticker.C {
		err := scrapeFeeds(s)
		if err != nil {
			fmt.Println("Error scraping feeds:", err)
		}
	}
}

func scrapeFeeds(s *state.State) error {
	feed, err := s.DB.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("retrieving next feed: %w", err)
	}

	if err := s.DB.MarkFeedFetched(context.Background(), feed.ID); err != nil {
		return fmt.Errorf("marking feed fetched: %w", err)
	}

	rssFeed, err := rss.FetchFeed(context.Background(), feed.Url)
	if err != nil {
		return fmt.Errorf("fetching feed: %w", err)
	}

	for _, item := range rssFeed.Channel.Item {
		publishedAt, err := parsePubDate(item.PubDate)
		if err != nil {
			fmt.Printf("couldn't parse date %s: %v\n", item.PubDate, err)
			continue
		}

		_, err = s.DB.CreatePost(context.Background(), database.CreatePostParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Title:     item.Title,
			Url:       item.Link,
			Description: sql.NullString{
				String: item.Description,
				Valid:  item.Description != "",
			},
			PublishedAt: publishedAt,
			FeedID:      feed.ID,
		})
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key") {
				continue
			}
			fmt.Println(err)
		}
	}

	return nil
}

func handlerBrowse(s *state.State, cmd Command, user database.User) error {
	limit := 2
	if len(cmd.Args) > 0 {
		n, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("parsing limit: %w", err)
		}
		limit = n
	}

	posts, err := s.DB.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("getting posts: %w", err)
	}

	for _, post := range posts {
		fmt.Printf("- %s\n", post.Title)
		if post.Description.Valid {
			fmt.Printf("  %s\n", post.Description.String)
		}
		fmt.Printf("  Published: %s\n\n", post.PublishedAt.Format(time.RFC1123))
	}

	return nil
}

func parsePubDate(s string) (time.Time, error) {
	formats := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC3339,
		time.RFC822Z,
		time.RFC822,
		"2006-01-02",
	}
	for _, format := range formats {
		t, err := time.Parse(format, s)
		if err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unable to parse date: %s", s)
}

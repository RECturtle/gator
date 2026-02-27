package commands

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/recturtle/gator/internal/database"
	"github.com/recturtle/gator/internal/state"
)

func handlerUsers(s *state.State, _ Command) error {
	users, err := s.DB.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("retrieving users: %w", err)
	}

	maxLen := 0
	for _, user := range users {
		if len(user) > maxLen {
			maxLen = len(user)
		}
	}
	for _, user := range users {
		if user == s.Cfg.CurrentUser {
			fmt.Printf("* %-*s (current)\n", maxLen, user)
		} else {
			fmt.Printf("* %s\n", user)
		}
	}
	return nil
}

func handlerLogin(s *state.State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return errors.New("must provide a username")
	}

	_, err := s.DB.GetUser(context.Background(), cmd.Args[0])
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("user %q not found", cmd.Args[0])
	}
	if err != nil {
		return fmt.Errorf("looking up user: %w", err)
	}

	if err := s.Cfg.SetUser(cmd.Args[0]); err != nil {
		return err
	}
	fmt.Println("username set to", cmd.Args[0])
	return nil
}

func handlerRegister(s *state.State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return errors.New("must provide a username")
	}

	args := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Args[0],
	}

	_, err := s.DB.CreateUser(context.Background(), args)
	if err != nil {
		return fmt.Errorf("creating user: %w", err)
	}

	if err := s.Cfg.SetUser(cmd.Args[0]); err != nil {
		return err
	}

	fmt.Println("user created", cmd.Args[0])
	return nil
}

func handlerReset(s *state.State, _ Command) error {
	if err := s.DB.DeleteUsers(context.Background()); err != nil {
		return fmt.Errorf("resetting users: %w", err)
	}
	return nil
}

func handlerAddFeed(s *state.State, cmd Command, user database.User) error {
	if len(cmd.Args) < 2 {
		return errors.New("must provide a name and url")
	}

	args := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Args[0],
		Url:       cmd.Args[1],
		UserID:    user.ID,
	}

	feed, err := s.DB.CreateFeed(context.Background(), args)
	if err != nil {
		return fmt.Errorf("creating feed: %w", err)
	}

	fmt.Println("--- Feed Created ---")
	fmt.Printf("Feed | %s\n", feed.Name)

	return followFeed(s, user, feed)
}

func handlerFeeds(s *state.State, _ Command) error {
	feeds, err := s.DB.GetFeedsWithUsers(context.Background())
	if err != nil {
		return fmt.Errorf("retrieving all feeds: %w", err)
	}

	fmt.Println("--- Feeds ---")
	for _, feed := range feeds {
		fmt.Printf("Feed | %s\n", feed.Name)
		fmt.Printf("URL  | %s\n", feed.Url)
		fmt.Printf("User | %s\n", feed.UserName)
		fmt.Println("---")
	}
	return nil
}

func handlerFollow(s *state.State, cmd Command, user database.User) error {
	if len(cmd.Args) == 0 {
		return errors.New("must provide a url")
	}

	feed, err := s.DB.GetFeedByUrl(context.Background(), cmd.Args[0])
	if err != nil {
		return fmt.Errorf("retrieving feed: %w", err)
	}

	return followFeed(s, user, feed)
}

func handlerFollowing(s *state.State, _ Command, user database.User) error {
	following, err := s.DB.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("retrieving followed feeds for user: %w", err)
	}

	fmt.Println("--- Following ---")
	for _, feed := range following {
		fmt.Printf("Feed | %s\n", feed.FeedName)
	}
	return nil
}

func handlerUnfollow(s *state.State, cmd Command, user database.User) error {
	if len(cmd.Args) == 0 {
		return errors.New("must provide a url")
	}

	feed, err := s.DB.GetFeedByUrl(context.Background(), cmd.Args[0])
	if err != nil {
		return fmt.Errorf("retrieving feed: %w", err)
	}

	err = s.DB.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("unfollowing feed: %w", err)
	}

	fmt.Printf("Unfollowed %s\n", feed.Name)
	return nil
}

func followFeed(s *state.State, u database.User, f database.Feed) error {
	args := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    u.ID,
		FeedID:    f.ID,
	}

	feedFollow, err := s.DB.CreateFeedFollow(context.Background(), args)
	if err != nil {
		return fmt.Errorf("following feed: %w", err)
	}

	fmt.Println("--- Followed ---")
	fmt.Printf("Feed | %s\n", feedFollow.FeedName)
	fmt.Printf("User | %s\n", feedFollow.UserName)
	return nil
}

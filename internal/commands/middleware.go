package commands

import (
	"context"
	"fmt"

	"github.com/recturtle/gator/internal/database"
	"github.com/recturtle/gator/internal/state"
)

func middlewareLoggedIn(handler func(s *state.State, cmd Command, user database.User) error) func(*state.State, Command) error {
	return func(s *state.State, cmd Command) error {
		if s.Cfg.CurrentUser == "" {
			return fmt.Errorf("not logged in, run 'register' or 'login' first")
		}
		user, err := s.DB.GetUser(context.Background(), s.Cfg.CurrentUser)
		if err != nil {
			return fmt.Errorf("retrieving current user: %w", err)
		}
		return handler(s, cmd, user)
	}
}

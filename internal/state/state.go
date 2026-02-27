package state

import (
	"github.com/recturtle/gator/internal/config"
	"github.com/recturtle/gator/internal/database"
)

type State struct {
	DB  *database.Queries
	Cfg *config.Config
}

func New(c *config.Config, d *database.Queries) *State {
	return &State{DB: d, Cfg: c}
}

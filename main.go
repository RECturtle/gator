package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"

	"github.com/recturtle/gator/internal/commands"
	"github.com/recturtle/gator/internal/config"
	"github.com/recturtle/gator/internal/database"
	"github.com/recturtle/gator/internal/state"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		log.Fatal("must provide a command to run")
	}

	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		log.Fatal(err)
	}
	dbQueries := database.New(db)

	s := state.New(cfg, dbQueries)
	c := commands.NewCommands()
	cmd := commands.NewCommand(os.Args[1], os.Args[2:])

	if err := c.Run(s, cmd); err != nil {
		log.Fatal(err)
	}
}

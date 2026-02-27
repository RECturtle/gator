package commands

import (
	"github.com/recturtle/gator/internal/state"
)

type HandlerFunc func(*state.State, Command) error

type Commands struct {
	cmds map[string]HandlerFunc
}

type Command struct {
	Name string
	Args []string
}

func NewCommand(name string, args []string) Command {
	return Command{Name: name, Args: args}
}

func NewCommands() *Commands {
	cmds := &Commands{cmds: make(map[string]HandlerFunc)}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))
	return cmds
}

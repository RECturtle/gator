package commands

import (
	"fmt"

	"github.com/recturtle/gator/internal/state"
)

func (c *Commands) Run(s *state.State, cmd Command) error {
	commandFunc, ok := c.cmds[cmd.Name]
	if !ok {
		return fmt.Errorf("command not found: %s", cmd.Name)
	}

	return commandFunc(s, cmd)
}

func (c *Commands) register(name string, f HandlerFunc) {
	c.cmds[name] = f
}

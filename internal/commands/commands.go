package commands

import (
	"fmt"

	"github.com/spiron09/gator/internal/state"
)

type Command struct {
	Name string
	Args []string
}

type Commands struct {
	CmdNames map[string]func(*state.State,Command) error
}

func (c *Commands) Run(s *state.State, cmd Command) error {
	f , ok := c.CmdNames[cmd.Name]
	if !ok {
		return fmt.Errorf("Command not found!")
	}
	f(s,cmd)
	return nil
}

func (c *Commands) Register(name string, f func(*state.State,Command) error ){
	c.CmdNames[name] = f
}

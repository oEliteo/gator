package main

import (
	"fmt"

	"github.com/oeliteo/gator/internal/config"
	"github.com/oeliteo/gator/internal/database"
)

type command struct {
	name string
	args []string
}

type commands struct {
	commands map[string]func(*state, command) error
}

type state struct {
	db  *database.Queries
	cfg *config.Config
}

func (c *commands) run(s *state, cmd command) error {
	cmdToRun, exists := c.commands[cmd.name]
	if !exists {
		return fmt.Errorf("command \"%v\" does not exist.\n", cmd.name)
	}
	err := cmdToRun(s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.commands[name] = f
}

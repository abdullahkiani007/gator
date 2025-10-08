package main

import (
	"fmt"
)

type commands struct {
	CmdMap map[string]func(*state, command) error
}
type command struct {
	Name string
	Args []string
}

func (c *commands) Run(s *state, cmd command) error {
	f, ok := c.CmdMap[cmd.Name]
	if !ok {
		return fmt.Errorf("%s Command is not registerd", cmd.Name)
	}
	err := f(s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (c *commands) Register(name string, f func(*state, command) error) error {
	_, ok := c.CmdMap[name]
	if ok {
		fmt.Printf("Command %s is already registered", name)
		return nil
	}
	c.CmdMap[name] = f
	return nil
}

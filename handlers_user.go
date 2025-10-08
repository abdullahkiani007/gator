package main

import (
	"errors"
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) < 1 {
		return errors.New("the login handler expects a single argument, the username")
	}
	s.Config.SetUser(cmd.Args[0])
	fmt.Printf("the user has been set to %s ", cmd.Args[0])
	return nil
}

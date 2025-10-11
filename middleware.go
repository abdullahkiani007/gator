package main

import (
	"context"
	"fmt"

	"github.com/abdullahkiani007/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {

	return func(s *state, cmd command) error {
		u, err := s.dbQueries.GetUser(context.Background(), s.config.Current_user_name)
		if err != nil {
			fmt.Print(err)
			return err
		}
		err = handler(s, cmd, u)
		return err
	}
}

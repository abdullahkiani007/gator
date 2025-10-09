package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) < 1 {
		return errors.New("the login handler expects a single argument, the username")
	}
	query := s.dbQueries
	_, err := query.GetUser(context.Background(), cmd.Args[0])
	if err != nil {
		return err
	}
	s.config.SetUser(cmd.Args[0])
	fmt.Printf("the user has been set to %s ", cmd.Args[0])
	return nil
}

func register(s *state, cmd command) error {
	if len(cmd.Args) < 1 {
		return errors.New("the login handler expects a single argument, the username")
	}

	query := s.dbQueries
	args := struct {
		ID        uuid.UUID
		CreatedAt time.Time
		UpdatedAt time.Time
		Name      string
	}{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Args[0],
	}
	user, err := query.CreateUser(context.Background(), args)
	fmt.Printf("user %v", user)
	if err != nil {
		fmt.Printf("got error %v", err)
		return err
	}
	s.config.SetUser(cmd.Args[0])

	return nil
}

func reset(s *state, _ command) error {
	query := s.dbQueries
	var err error
	err = query.ResetUser(context.Background())
	if err != nil {
		return err
	}
	err = query.ResetFeed(context.Background())

	return err
}

func getUsers(s *state, _ command) error {
	query := s.dbQueries
	users, err := query.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for i := range len(users) {
		if users[i].Name == s.config.Current_user_name {
			fmt.Printf("%v (current)\n", users[i].Name)

		} else {

			fmt.Printf("%v\n", users[i].Name)
		}
	}
	return nil
}

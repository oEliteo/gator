package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/oeliteo/gator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("The %v handler requires a username.\n", cmd.name)
	}
	dbUser, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	err = s.cfg.SetUser(dbUser.Name)
	if err != nil {
		return err
	}
	fmt.Printf("Current User Set To: %v\n", cmd.args[0])
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("The %v handler requires a username.\n", cmd.name)
	}
	dbUser, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		Name:      cmd.args[0],
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	if err != nil {
		return err
	}
	err = s.cfg.SetUser(dbUser.Name)
	if err != nil {
		return err
	}
	fmt.Printf("Created user %v and registered them in the database.\n", dbUser.Name)
	return nil
}

func handlerUsers(s *state, cmd command) error {
	fmt.Printf("Running %v\n", cmd.name)
	dbUsers, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}

	for _, user := range dbUsers {
		if user.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %v (current)\n", user.Name)
		} else {
			fmt.Printf("* %v\n", user.Name)
		}
	}
	return nil
}

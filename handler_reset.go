package main

import (
	"context"
	"fmt"
)

func handlerReset(s *state, cmd command) error {
	fmt.Printf("Running %v...\n", cmd.name)
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return err
	}
	fmt.Println("Successfully Deleted Users.")
	return nil
}

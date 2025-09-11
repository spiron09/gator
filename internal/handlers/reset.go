package handlers

import (
	"context"
	"fmt"

	"github.com/spiron09/gator/internal/commands"
	"github.com/spiron09/gator/internal/state"
)

func Reset(s *state.State, cmd commands.Command) error {

	err := s.Db.DeleteUsers(context.Background())

	if err != nil {
		return fmt.Errorf("Error reseting database: %v\n", err)
	}

	fmt.Printf("Database has been reset sucesfully!\n")

	return nil
}
package handlers

import (
	"context"
	"fmt"

	"github.com/spiron09/gator/internal/commands"
	"github.com/spiron09/gator/internal/config"
	"github.com/spiron09/gator/internal/state"
)

func Login(s *state.State, cmd commands.Command) error {

	if len(cmd.Args) != 1 {
		return fmt.Errorf("The login command expects a username")
	}

	userName := cmd.Args[0]

	dbUserObj, err := s.Db.GetUser(context.Background(),userName)

	if err != nil {
		return fmt.Errorf("User does not exit in the database")
	}

	err = config.SetUser(userName,s.Cfg)

	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Printf("User set to %s\n",dbUserObj.Name)

	return nil
}
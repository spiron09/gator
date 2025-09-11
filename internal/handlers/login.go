package handlers

import (
	"fmt"
	"log"

	"github.com/spiron09/gator/internal/commands"
	"github.com/spiron09/gator/internal/config"
	"github.com/spiron09/gator/internal/state"
)

func Login(s *state.State, cmd commands.Command) error {

	if len(cmd.Args) == 0 {
		log.Fatal("The login command expects a username")
	}

	userName := cmd.Args[0]

	config.SetUser(userName,s.St)

	fmt.Printf("User set to %s\n",userName)

	return nil
}
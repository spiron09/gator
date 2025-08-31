package main

import (
	"log"
	"os"

	"github.com/spiron09/gator/internal/commands"
	"github.com/spiron09/gator/internal/config"
	"github.com/spiron09/gator/internal/handlers"
	"github.com/spiron09/gator/internal/state"
)
func main () {
	cfg,err := config.Read()
	if err != nil {
		log.Fatal(err)
	}

	appState := state.State{
		St: cfg,
	}

	cmds := commands.Commands{
		CmdNames: make(map[string]func(*state.State, commands.Command) error),
	}
	
	//register the login command
	cmds.Register("login",handlers.Login)

	//user os.args to get the command-line args passed by the user
	args := os.Args[1:]

	if len(args) < 1 {
		log.Fatal("Not enough arguments provided")
	}

	cmdName := args[0]
	argsSlice := args[1:]
	
	cmds.Run(&appState,commands.Command{
		Name: cmdName,
		Args: argsSlice,
	})
}
package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/spiron09/gator/internal/commands"
	"github.com/spiron09/gator/internal/config"
	"github.com/spiron09/gator/internal/database"
	"github.com/spiron09/gator/internal/handlers"
	"github.com/spiron09/gator/internal/state"
)
func main () {
	cfg,err := config.Read()
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("postgres",cfg.DbUrl)

	if err != nil {
		log.Fatal(err)
	}

	dbQueries := database.New(db)
	appState := state.State{
		Cfg: cfg,
		Db: dbQueries,
	}

	cmds := commands.Commands{
		CmdNames: make(map[string]func(*state.State, commands.Command) error),
	}
	
	//register the login command
	cmds.Register("login",handlers.Login)

	//register the register command
	cmds.Register("register",handlers.Register)

	//register the reset command
	cmds.Register("reset",handlers.Reset)

	//register the users command
	cmds.Register("users",handlers.Users)

	cmds.Register("agg",handlers.Agg)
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
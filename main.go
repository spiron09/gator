package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/spiron09/gator/internal/commands"
	"github.com/spiron09/gator/internal/config"
	"github.com/spiron09/gator/internal/database"
	"github.com/spiron09/gator/internal/handlers"
	"github.com/spiron09/gator/internal/middleware"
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
	
	cmds.Register("login",handlers.Login)
	cmds.Register("register",handlers.Register)
	cmds.Register("reset",handlers.Reset)
	cmds.Register("users",handlers.Users)
	cmds.Register("agg",handlers.Agg)
	cmds.Register("addfeed", middleware.MiddlewareLoggedIn(handlers.AddFeed))
	cmds.Register("feeds", handlers.Feeds)
	cmds.Register("follow", middleware.MiddlewareLoggedIn(handlers.Follow))
	cmds.Register("following", middleware.MiddlewareLoggedIn(handlers.Following))
	cmds.Register("unfollow", middleware.MiddlewareLoggedIn(handlers.Unfollow))
	cmds.Register("browse", middleware.MiddlewareLoggedIn(handlers.Browse))
	//user os.args to get the command-line args passed by the user
	args := os.Args[1:]

	if len(args) < 1 {
		log.Fatal("Not enough arguments provided")
	}

	cmdName := args[0]
	argsSlice := args[1:]
	
	err = cmds.Run(&appState,commands.Command{
		Name: cmdName,
		Args: argsSlice,
	})
	
	if err != nil {
		fmt.Printf("%v\n",err)
	}
}
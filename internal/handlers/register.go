package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/spiron09/gator/internal/commands"
	"github.com/spiron09/gator/internal/config"
	"github.com/spiron09/gator/internal/database"
	"github.com/spiron09/gator/internal/state"
)

func Register(s *state.State, cmd commands.Command) error {
	
	if(len(cmd.Args) != 1){
		return fmt.Errorf("The register command expects a username\n")
	}

	name := cmd.Args[0]

	_ , err := s.Db.GetUser(context.Background(),name)
	
	if err != sql.ErrNoRows {
		return fmt.Errorf("User with name ",name," already exits\n")
	}

	currentTime := time.Now().UTC()

	newDbUserObj, err := s.Db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
		Name:      name,
	})

	if err != nil {
		return fmt.Errorf("could not create user: %w",err)	
	}

	err = config.SetUser(name,s.Cfg)

	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Printf("User with name %s created succesfully\n",name)
	fmt.Printf("ID: %v\ncreated_at: %v\nupdated_at: %v\nName: %v\n", newDbUserObj.ID, newDbUserObj.CreatedAt, newDbUserObj.UpdatedAt, newDbUserObj.Name)

	return nil
}
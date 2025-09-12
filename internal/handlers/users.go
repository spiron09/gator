package handlers

import (
	"context"
	"fmt"

	"github.com/spiron09/gator/internal/commands"
	"github.com/spiron09/gator/internal/state"
)

func Users(s *state.State, cmd commands.Command) error {

	usersObj , err := s.Db.GetUsers(context.Background())

	if err != nil {
		return fmt.Errorf("failed to get user data %v",err)
	}

	for _ , user := range usersObj {
		if(user.Name == s.Cfg.CurrentUserName){
			fmt.Printf("%v (current)\n",user.Name)
		} else {
			fmt.Println(user.Name)
		}
	}	

	return nil
}
package middleware

import (
	"context"

	"github.com/spiron09/gator/internal/commands"
	"github.com/spiron09/gator/internal/database"
	"github.com/spiron09/gator/internal/state"
)

func MiddlewareLoggedIn (handler func(s* state.State, cmd commands.Command, user database.User) error) func(*state.State, commands.Command) error {
	return func(s* state.State, cmd commands.Command) error {
		user , err := s.Db.GetUser(context.Background(), s.Cfg.CurrentUserName)
		
		if err != nil {
			return err
		}
		
		return handler(s, cmd, user)
	}
}
package handlers

import (
	"context"
	"fmt"

	"github.com/spiron09/gator/internal/commands"
	"github.com/spiron09/gator/internal/state"
)

func Following(s* state.State, cmd commands.Command) error {
	currentUser , err := s.Db.GetUser(context.Background(), s.Cfg.CurrentUserName)
	
	if err != nil {
		return fmt.Errorf("error occured while getting user %v", err)
	}
	
	feedsFollowing , err := s.Db.GetFeedFollowsForUser(context.Background(), currentUser.ID)
	
	if err != nil {
		return fmt.Errorf("error occured while getting data %v", err)
	}
	
	// fmt.Println(feedsFollowing)
	fmt.Println("You are following")
	for _ , feed := range feedsFollowing {
		fmt.Println(feed.FeedName)
	}
	return nil
}
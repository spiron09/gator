package handlers

import (
	"context"
	"fmt"

	"github.com/spiron09/gator/internal/commands"
	"github.com/spiron09/gator/internal/database"
	"github.com/spiron09/gator/internal/state"
)

func Following(s* state.State, cmd commands.Command, user database.User) error {
	
	feedsFollowing , err := s.Db.GetFeedFollowsForUser(context.Background(), user.ID)
	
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
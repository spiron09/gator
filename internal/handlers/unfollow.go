package handlers

import (
	"context"
	"fmt"

	"github.com/spiron09/gator/internal/commands"
	"github.com/spiron09/gator/internal/database"
	"github.com/spiron09/gator/internal/state"
)

func Unfollow(s* state.State, cmd commands.Command, user database.User) error {
	if len(cmd.Args) > 1 {
		return fmt.Errorf("Usage: unfollow <feed_url>")
	}
	
	feedUrl := cmd.Args[0];
	
	feed , err := s.Db.GetFeedForUrl(context.Background(), feedUrl)
	if err!=nil {
		return fmt.Errorf("error fetching feed %v", err)
	}
	
	err = s.Db.DeleteFeedFollowForUser(context.Background(), database.DeleteFeedFollowForUserParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	
	if err != nil {
		return fmt.Errorf("error unfollowing the page %v", err)
	}
	
	fmt.Printf("You have unfollowed '%s' succesfully!\n", feedUrl)
	
	return nil
}
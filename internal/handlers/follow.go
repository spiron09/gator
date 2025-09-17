package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/spiron09/gator/internal/commands"
	"github.com/spiron09/gator/internal/database"
	"github.com/spiron09/gator/internal/state"
)

func Follow(s* state.State, cmd commands.Command,user database.User) error {
	
	if len(cmd.Args) != 1 {
		return fmt.Errorf("Usage: follow <url>\n")
	}
	
	feedUrl := cmd.Args[0]
	currentTime := time.Now().UTC()
	
	feedObj,err := s.Db.GetFeedForUrl(context.Background(), feedUrl)
	
	if err != nil {
		return fmt.Errorf("error occured while fetching feed %v", err)
	}
	
	newFollowFeedObj , err := s.Db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
		UserID: user.ID,
		FeedID: feedObj.ID,
	})
	
	if err != nil {
		return fmt.Errorf("error occured while creating the record %v", err)
	}
	
	fmt.Printf("You are now following %v!\n", feedUrl)
	
	fmt.Println(newFollowFeedObj)
	
	return nil
}
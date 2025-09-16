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

func AddFeed(s* state.State, cmd commands.Command) error {
	if len(cmd.Args) != 2 {
		return fmt.Errorf("\nusage:\naddFeed <name of feed> <feed url>\n")
	}
	
	feedName := cmd.Args[0]
	feedUrl := cmd.Args[1]
	
	currentUser,err := s.Db.GetUser(context.Background(), s.Cfg.CurrentUserName);
	if err != nil {
		return fmt.Errorf("error where fetching user. Error: %v", err)
	}
	
	currentTime := time.Now().UTC()
	createdFeed , err := s.Db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID: uuid.New(),
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
		Name: feedName,
		Url: feedUrl,
		UserID: currentUser.ID,
	})
	
	createdFeedFollow , err := s.Db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
		UserID: currentUser.ID,
		FeedID: createdFeed.ID,
	})
	
	if err != nil {
		return fmt.Errorf("error occured while creating record %v", err)
	}
	
	fmt.Println(createdFeedFollow)
	
	fmt.Printf("Feed Name %s (ID: %v)\nURL %s\nUser %v\n",createdFeed.Name,createdFeed.ID,createdFeed.Url,createdFeed.UserID)
	
	return nil
}
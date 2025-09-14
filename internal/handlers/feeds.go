package handlers

import (
	"context"
	"fmt"

	"github.com/spiron09/gator/internal/commands"
	"github.com/spiron09/gator/internal/database"
	"github.com/spiron09/gator/internal/state"
)
func printFeed(feed database.GetFeedsRow) {
	fmt.Printf("Feed Name: %v\n",feed.FeedsName)
	fmt.Printf("Feed URL: %v\n", feed.FeedsUrl)
	fmt.Printf("User: %v\n",feed.UserName)
}
func Feeds(s* state.State, cmd commands.Command) error {
	feeds, err := s.Db.GetFeeds(context.Background())
	
	if err != nil {
		return fmt.Errorf("an error occured: %v\n", err)
	}
	
	for i , feed := range feeds {
		fmt.Println("--------------")
		fmt.Printf("Feed %v\n",i+1)
		fmt.Println("--------------")
		printFeed(feed)
	}
	
	return nil
}
package handlers

import (
	"context"
	"fmt"

	"github.com/spiron09/gator/internal/commands"
	"github.com/spiron09/gator/internal/rss"
	"github.com/spiron09/gator/internal/state"
)

func Agg(s *state.State, cmd commands.Command) error {
	feedUrl := "https://www.wagslane.dev/index.xml"

	rssFeed , err := rss.FetchFeed(context.Background(),feedUrl)

	if err != nil {
		return fmt.Errorf("an error occured %v",err)
	}

	fmt.Print(rssFeed)
	
	return nil
}
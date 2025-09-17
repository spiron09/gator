package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/spiron09/gator/internal/commands"
	"github.com/spiron09/gator/internal/database"
	"github.com/spiron09/gator/internal/rss"
	"github.com/spiron09/gator/internal/state"
)

func scrapeFeeds(s* state.State) error {
	nextFeed , err := s.Db.GetNextFeedtoFetch(context.Background())
	if err != nil {
		return fmt.Errorf("error fetching feeds %v",err)
	}
	
	err = s.Db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{
		ID: nextFeed.ID,
		LastFetched: sql.NullTime{
			Time: time.Now().UTC(),
			Valid: true,
		},
	})
	
	if err != nil {
		return fmt.Errorf("error while setting last_fetched %v", err)
	}
	
	rssFeed, err := rss.FetchFeed(context.Background(), nextFeed.Url)
	if err != nil {
		return fmt.Errorf("error while fetching feed: %v", err)
	}
	for _ , item := range rssFeed.Channel.Item {
		publish_date, err := time.Parse(time.RFC1123Z, item.PubDate)
		
		if err != nil {
			fmt.Printf("error while parsing post date: %v", err)
			return nil
		}
		post , err := s.Db.CreatePost(context.Background(), database.CreatePostParams{
			ID: uuid.New(),
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			FeedID: nextFeed.ID,
			Title: item.Title,
			Description: item.Description,
			PublishedAt: publish_date,
			Url: item.Link,
		})
		
		if err != nil {
			return fmt.Errorf("error while creating post: %v\n", err)
		}
		
		fmt.Printf("Post fetched: %v\n", post.Title)
	}
	return nil
}

func Agg(s* state.State,cmd commands.Command) error {
	
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: agg <timeBetweenSeconds>\n")
	}
	
	timeString := cmd.Args[0];
	timeBetweenRequests,err := time.ParseDuration(timeString)
	if err != nil {
		return fmt.Errorf("error while parsing string: %v", err)
	}
	
	fmt.Printf("Collecting feeds every %v\n",timeBetweenRequests)
	
	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}
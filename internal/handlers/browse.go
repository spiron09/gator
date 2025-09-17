package handlers

import (
	"context"
	"fmt"
	"strconv"

	"github.com/spiron09/gator/internal/commands"
	"github.com/spiron09/gator/internal/database"
	"github.com/spiron09/gator/internal/state"
)

func Browse(s* state.State, cmd commands.Command, user database.User) error {
	var limit int64 = 2
	if len(cmd.Args) == 1 {
		parsedLimit, err := strconv.ParseInt(cmd.Args[0], 10, 64)
		if err != nil {
			fmt.Printf("error while parsing limit: %v\n", err)
			return nil
		}
		
		limit = parsedLimit
	}
	
	posts, err := s.Db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit: int32(limit),
	})
	
	if err != nil {
		fmt.Printf("error while fetching posts:%v\n", err)
		return nil
	}
	
	for i , post := range posts {
		fmt.Printf("Post %v\n\n",i)
		fmt.Printf("Title: %v\n\n", post.Title)
		fmt.Println(post.Description)
	}
	return nil
}
package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/oeliteo/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	ctx := context.Background()
	limit := int32(2)
	if len(cmd.args) == 1 {
		val, err := strconv.ParseInt(cmd.args[0], 10, 32)
		if err != nil {
			return err
		}
		limit = int32(val)

		if limit < 1 {
			limit = int32(2)
		}
	}

	getPostArgs := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	}

	posts, err := s.db.GetPostsForUser(ctx, getPostArgs)
	if err != nil {
		return err
	}
	for _, post := range posts {
		description := "N/A"
		if post.Description.Valid {
			description = post.Description.String
		}
		pubDate := "N/A"
		if post.PublishedAt.Valid {
			pubDate = post.PublishedAt.Time.String()
		}
		description = htmlHelper(description)
		fmt.Println("===================================")
		fmt.Printf("Title: %v\n", post.Title)
		fmt.Printf("Link : %v\n", post.Url)
		fmt.Printf("Feed : %v\n", post.FeedName)
		fmt.Printf("Description: %v\n", description)
		fmt.Printf("Published: %v\n", pubDate)
		fmt.Println("===================================")
	}
	return nil
}

func htmlHelper(s string) string {
	tmp := ""
	flag := false
	for _, c := range s {
		if c == '<' {
			flag = true
		}
		if c == '>' {
			flag = false
		}
		if !flag && c != '>' {
			tmp = tmp + string(c)
		}
	}
	return strings.TrimSpace(tmp)
}

package main

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/oeliteo/gator/internal/database"
	"time"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {
	ctx := context.Background()

	if len(cmd.args) < 2 {
		return fmt.Errorf("The '%v' requires two positional arguments: name and url\n", cmd.name)
	}
	feedArgs := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
		Url:       cmd.args[1],
		UserID:    user.ID,
	}

	feed, err := s.db.CreateFeed(ctx, feedArgs)
	if err != nil {
		return err
	}

	feedFollowArgs := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		FeedID:    feed.ID,
		UserID:    user.ID,
	}

	feedFollow, err := s.db.CreateFeedFollow(ctx, feedFollowArgs)

	if err != nil {
		return err
	}

	fmt.Printf("User: %v Just Followed Feed: %v\n", feedFollow.UserName, feedFollow.FeedName)

	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		fmt.Printf("Feed Name: %v\n", feed.Name)
		fmt.Printf("Feed URL: %v\n", feed.Url)
		fmt.Printf("Created By: %v\n", feed.UserName)
	}

	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	ctx := context.Background()
	if len(cmd.args) < 1 {
		return fmt.Errorf("The '%v' command requires a single positional argument: url\n", cmd.name)
	}

	feed, err := s.db.GetFeed(ctx, cmd.args[0])
	if err != nil {
		return err
	}

	feedFollowArgs := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		FeedID:    feed.ID,
		UserID:    user.ID,
	}

	feedFollow, err := s.db.CreateFeedFollow(ctx, feedFollowArgs)

	if err != nil {
		return err
	}

	fmt.Printf("Created Feed Follow For | Feed: %v | User: %v", feedFollow.FeedName, feedFollow.UserName)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	ctx := context.Background()
	follows, err := s.db.GetFeedFollowsForUser(ctx, user.ID)

	if err != nil {
		return err
	}

	for _, follow := range follows {
		fmt.Printf("%v\n", follow.FeedName)
	}

	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("The %v command requires one positional argument: url", cmd.name)
	}

	ctx := context.Background()

	feed, err := s.db.GetFeed(ctx, cmd.args[0])
	if err != nil {
		return err
	}

	deleteFollowArgs := database.DeleteFollowForUserByIDSParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	err = s.db.DeleteFollowForUserByIDS(ctx, deleteFollowArgs)

	if err != nil {
		return err
	}

	return nil
}

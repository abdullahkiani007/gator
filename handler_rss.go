package main

import (
	"context"
	"fmt"
)

func handlerAgg(s *state, _ command) error {
	feed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return fmt.Errorf("couldn't fetch feed: %w", err)
	}
	fmt.Printf("Feed: %+v\n", feed)
	return nil
}

func handleAddFeed(s *state, cmd command) error {
	if len(cmd.Args) < 2 {
		return fmt.Errorf("invalid number of args")
	}
	feed, err := addFeed(context.Background(), s.dbQueries, s.config.Current_user_name, cmd.Args[0], cmd.Args[1])
	if err != nil {
		return err
	}
	follow(context.Background(), s.dbQueries, s.config.Current_user_name, cmd.Args[1])

	fmt.Printf("feed added: %v", feed)
	return nil

}

func handleListFeeds(s *state, cmd command) error {
	feeds, err := listFeeds(context.Background(), s.dbQueries)
	if err != nil {
		return err
	}

	fmt.Printf("Feeds %v", feeds)
	return nil
}

func handleFeedFollow(s *state, cmd command) error {
	err := follow(context.Background(), s.dbQueries, s.config.Current_user_name, cmd.Args[0])
	return err
}

func handleListFollowingFeeds(s *state, cmd command) error {
	feeds, err := listFollowing(context.Background(), s.dbQueries, s.config.Current_user_name)
	if err != nil {
		return err
	}
	fmt.Println("====================\n\nFeeds Followed ")

	for _, val := range feeds {
		fmt.Printf("-> %v\n", val.FeedName)
	}

	return nil
}

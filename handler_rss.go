package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/abdullahkiani007/gator/internal/database"
)

func handlerAgg(s *state, cmd command) error {
	duration, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return err
	}
	fmt.Println("Initializing aggregating feeds...")
	ticker := time.NewTicker(duration)
	for {
		<-ticker.C
		err := scrapeFeeds(context.Background(), s.dbQueries)
		if err != nil {
			return err
		}
	}
}

func handleAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.Args) < 2 {
		return fmt.Errorf("invalid number of args")
	}
	feed, err := addFeed(context.Background(), s.dbQueries, user, cmd.Args[0], cmd.Args[1])
	if err != nil {
		return err
	}
	follow(context.Background(), s.dbQueries, user, cmd.Args[1])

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

func handleFeedFollow(s *state, cmd command, user database.User) error {
	err := follow(context.Background(), s.dbQueries, user, cmd.Args[0])
	return err
}
func handleUnFollowFeed(s *state, cmd command, user database.User) error {
	err := unFollow(context.Background(), s.dbQueries, cmd.Args[0], user)
	return err
}

func handleListFollowingFeeds(s *state, cmd command, user database.User) error {
	feeds, err := listFollowing(context.Background(), s.dbQueries, user)
	if err != nil {
		return err
	}
	fmt.Println("====================\n\nFeeds Followed ")

	for _, val := range feeds {
		fmt.Printf("-> %v\n", val.FeedName)
	}

	return nil
}

func handleFetchPosts(s *state, cmd command, user database.User) error {
	var err error
	limit := 10 // Default value for limit
	if len(cmd.Args) > 0 {
		limit, err = strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("invalid argument for limit: %v", err)
		}
	}

	posts, err := fetchPosts(context.Background(), s.dbQueries, user.ID, limit)
	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Println("===========================")
		fmt.Printf("Post: %v\n", post.Title)
		fmt.Printf("Feed: %v\n", post.FeedName)
		fmt.Printf("Description: %v\n", parseHtml(post.Description))

	}

	return nil
}

func parseHtml(str string) string {
	open := false
	var s string
	for _, val := range str {
		if val == '<' {
			open = true
			continue
		} else if val == '>' && open {
			open = false
		} else {
			if !open {
				w := string(val)
				s += strings.Trim(w, "") + ""
			}
		}
	}
	return s
}

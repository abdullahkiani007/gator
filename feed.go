package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/abdullahkiani007/gator/internal/database"
	"github.com/google/uuid"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	feedURL = strings.Trim(feedURL, " ")
	fmt.Printf("fetching feed in fetch feed %v\n", feedURL)
	client := http.Client{}

	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	fmt.Println("working fine till here")
	if err != nil {
		fmt.Printf("error in creating reqqqq")
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	fmt.Println("request created")
	req.Header.Set("User-Agent", "gator")
	fmt.Println("initializing response...")
	var res *http.Response
	fmt.Println("sending request to fetch rss feed")
	res, err = client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error fetching feed: %w", err)
	}
	defer res.Body.Close() // Don't forget to close the body

	// Check status code
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}
	fmt.Printf("body received %v", res.Body)
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("error fetching feed: %w", err)
	}
	rawRss := RSSFeed{}
	xml.Unmarshal(body, &rawRss)

	rawRss.Channel.Description = html.UnescapeString(rawRss.Channel.Description)
	rawRss.Channel.Title = html.UnescapeString(rawRss.Channel.Title)

	for i := range len(rawRss.Channel.Item) {
		rawRss.Channel.Item[i].Title = html.UnescapeString(rawRss.Channel.Item[i].Title)
		rawRss.Channel.Item[i].Description = html.UnescapeString(rawRss.Channel.Item[i].Description)
	}

	return &rawRss, nil
}

func addFeed(ctx context.Context, db *database.Queries, user database.User, name string, url string) (database.Feed, error) {

	// u, err := db.GetUser(ctx, userName)
	// if err != nil {
	// 	fmt.Print(err)
	// 	return database.Feed{}, err
	// }

	feed := database.AddFeedParams{
		ID:        uuid.New(),
		Name:      name,
		Url:       url,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    uuid.MustParse(user.ID.String()),
	}

	f, err := db.AddFeed(ctx, feed)
	if err != nil {
		return database.Feed{}, err
	}
	return f, nil
}

func listFeeds(ctx context.Context, db *database.Queries) ([]database.GetFeedsRow, error) {
	feeds, err := db.GetFeeds(ctx)
	if err != nil {
		return []database.GetFeedsRow{}, err
	}

	return feeds, nil
}

func follow(ctx context.Context, db *database.Queries, user database.User, url string) error {
	// u, err := db.GetUser(ctx, userName)
	// if err != nil {
	// 	return err
	// }

	feed, err := db.GetFeedByURL(ctx, url)
	if err != nil {
		return err
	}

	args := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		FeedID:    feed.ID,
		UserID:    user.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	result, err := db.CreateFeedFollow(ctx, args)
	if err != nil {
		return err
	}
	fmt.Printf("result after follow %v", result)
	return nil

}

func unFollow(ctx context.Context, db *database.Queries, feed_url string, user database.User) error {
	feed, err := db.GetFeedByURL(ctx, feed_url)
	if err != nil {
		return err
	}

	args :=
		database.UnfollowFeedParams{
			FeedID: feed.ID,
			UserID: user.ID,
		}

	err = db.UnfollowFeed(ctx, args)
	return err
}

func listFollowing(ctx context.Context, db *database.Queries, user database.User) ([]database.GetFeedFollowsForUserRow, error) {
	// u, err := db.GetUser(ctx, userName)
	// if err != nil {
	// 	return []database.GetFeedFollowsForUserRow{}, err
	// }

	f, err := db.GetFeedFollowsForUser(ctx, user.ID)
	if err != nil {
		return []database.GetFeedFollowsForUserRow{}, err
	}

	return f, nil

}

func scrapeFeeds(ctx context.Context, db *database.Queries) error {
	fmt.Println("Fetching feed...")
	feed, err := db.GetNextFeedToFetch(ctx)
	if err != nil {
		return fmt.Errorf("error getting next feed: %w", err)
	}

	// // Check if feed was fetched recently (within last hour)
	// if feed.LastFetchedAt.Valid &&
	// 	time.Since(feed.LastFetchedAt.Time) < time.Hour {
	// 	fmt.Printf("Skipping feed %s - fetched recently\n", feed.Name)
	// 	return nil
	// }

	fmt.Printf("Feed fetched %v\n", feed.Name)

	fmt.Printf("settings feed as fetched %v", feed.ID)
	// Mark feed as fetched before processing
	if _, err := db.MarkFeedFetched(ctx, feed.ID); err != nil {
		return fmt.Errorf("error marking feed as fetched: %w", err)
	}

	// Fetch the feed content
	rssFeed, err := fetchFeed(ctx, feed.Url)
	if err != nil {
		return fmt.Errorf("error fetching feed %s: %w", feed.Name, err)
	}

	// Check if feed is nil before using it
	if rssFeed == nil {
		return fmt.Errorf("received nil feed from %s", feed.Url)
	}

	// Process feed items
	for _, item := range rssFeed.Channel.Item {
		// test this function
		savePost(ctx, db, item, feed.ID)
		fmt.Printf("--> {%v %v %v}\n",
			item.Title,
			item.Link,
			item.PubDate)
	}

	return nil
}

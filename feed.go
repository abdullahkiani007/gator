package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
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
	client := http.Client{}
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	req.Header.Set("User-Agent", "gator")
	if err != nil {
		return nil, err
	}

	var res *http.Response
	res, err = client.Do(req)
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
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

func addFeed(ctx context.Context, db *database.Queries, userName string, name string, url string) (database.Feed, error) {

	u, err := db.GetUser(ctx, userName)
	if err != nil {
		fmt.Print(err)
		return database.Feed{}, err
	}

	feed := database.AddFeedParams{
		ID:        uuid.New(),
		Name:      name,
		Url:       url,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    uuid.MustParse(u.ID.String()),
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

func follow(ctx context.Context, db *database.Queries, userName string, url string) error {
	u, err := db.GetUser(ctx, userName)
	if err != nil {
		return err
	}

	feed, err := db.GetFeedByURL(ctx, url)
	if err != nil {
		return err
	}

	args := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		FeedID:    feed.ID,
		UserID:    u.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	result, err := db.CreateFeedFollow(ctx, args)
	fmt.Printf("result after follow %v", result)
	return nil

}

func listFollowing(ctx context.Context, db *database.Queries, userName string) ([]database.GetFeedFollowsForUserRow, error) {
	u, err := db.GetUser(ctx, userName)
	if err != nil {
		return []database.GetFeedFollowsForUserRow{}, err
	}

	f, err := db.GetFeedFollowsForUser(ctx, u.ID)
	if err != nil {
		return []database.GetFeedFollowsForUserRow{}, err
	}

	return f, nil

}

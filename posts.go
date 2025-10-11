package main

import (
	"context"
	"fmt"
	"time"

	"github.com/abdullahkiani007/gator/internal/database"
	"github.com/google/uuid"
)

func savePost(ctx context.Context, db *database.Queries, post RSSItem, feed_id uuid.UUID) error {
	args := database.CreatePostParams{
		ID:          uuid.New(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Title:       post.Title,
		Description: post.Description,
		Url:         post.Link,
		FeedID:      feed_id,
		PublishedAt: func() time.Time {
			t, err := time.Parse(time.RFC1123, post.PubDate)
			if err != nil {
				return time.Time{} // Return zero time on error
			}
			return t
		}(),
	}

	p, err := db.CreatePost(ctx, args)
	if err != nil {
		return err
	}

	fmt.Printf("post inserted %v", p.Title)
	return nil
}

func fetchPosts(ctx context.Context, db *database.Queries, user_id uuid.UUID, limit int) ([]database.GetPostsForUserRow, error) {
	args := database.GetPostsForUserParams{
		UserID: user_id,
		Limit:  int32(limit),
	}
	posts, err := db.GetPostsForUser(ctx, args)
	if err != nil {
		return []database.GetPostsForUserRow{}, fmt.Errorf("error fetching posts for uesr %e", err)
	}

	return posts, nil

}

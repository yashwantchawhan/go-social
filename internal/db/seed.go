package db

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	"go-practice-social/internal/store"
)

func Seed(storage store.Storage) error {

	ctx := context.Background()

	// Step 1: Generate and insert users.
	users := generateUsers(100)

	for _, user := range users {
		if err := storage.User.Create(ctx, user); err != nil {
			return fmt.Errorf("failed to seed user: %w", err)
		}
	}

	log.Printf("Seeded %d users", len(users))

	// Step 2: Generate and insert posts.
	posts := generatePosts(200, users)

	for _, post := range posts {
		if err := storage.Posts.Create(ctx, post); err != nil {
			return fmt.Errorf("failed to seed post: %w", err)
		}
	}

	log.Printf("Seeded %d posts", len(posts))

	// Step 3: Generate and insert comments.
	comments := generateComments(500, users, posts)

	for _, comment := range comments {
		if err := storage.Comments.Create(ctx, comment); err != nil {
			return fmt.Errorf("failed to seed comment: %w", err)
		}
	}

	log.Printf("Seeded %d comments", len(comments))

	return nil
}

func generateUsers(num int) []*store.User {

	users := make([]*store.User, num)

	// Unique prefix for each seed execution.
	prefix := time.Now().UnixNano()

	for i := 0; i < num; i++ {

		username := fmt.Sprintf("seed_%d_%d", prefix, i)

		users[i] = &store.User{
			Username: username,
			Email:    username + "@example.com",
		}
	}

	return users
}

func generatePosts(
	num int,
	users []*store.User,
) []*store.Post {

	posts := make([]*store.Post, num)

	titles := []string{
		"Learning Go",
		"Backend Engineering",
		"Understanding PostgreSQL",
		"Building REST APIs",
		"System Design",
		"Database Transactions",
		"Concurrency in Go",
		"Microservices Architecture",
	}

	contents := []string{
		"Today I learned something new about backend engineering.",
		"Building scalable and reliable backend services.",
		"Understanding database performance and optimization.",
		"Exploring concurrency and goroutines in Go.",
		"Learning how to design production-ready APIs.",
	}

	tags := []string{
		"golang",
		"backend",
		"database",
		"learning",
		"system-design",
	}

	for i := 0; i < num; i++ {

		user := users[rand.Intn(len(users))]

		posts[i] = &store.Post{
			Title:   titles[rand.Intn(len(titles))],
			Content: contents[rand.Intn(len(contents))],
			UserID:  user.ID,
			Tags: []string{
				tags[rand.Intn(len(tags))],
			},
		}
	}

	return posts
}

func generateComments(
	num int,
	users []*store.User,
	posts []*store.Post,
) []*store.Comment {

	comments := make([]*store.Comment, num)

	contents := []string{
		"Great explanation!",
		"Thanks for sharing.",
		"This is very helpful.",
		"Interesting approach.",
		"I learned something new today.",
		"Looking forward to more posts.",
	}

	for i := 0; i < num; i++ {

		user := users[rand.Intn(len(users))]
		post := posts[rand.Intn(len(posts))]

		comments[i] = &store.Comment{
			UserID:  user.ID,
			PostID:  post.ID,
			Content: contents[rand.Intn(len(contents))],
		}
	}

	return comments
}

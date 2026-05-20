package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/mathias-schnell/blog_aggregator/internal/config"
	"github.com/mathias-schnell/blog_aggregator/internal/database"
)

const version = "1.0.0"

type command struct {
	name string
	args []string
}
type commands struct {
	callbacks map[string]func(*state, command) error
}

type state struct {
	db     *database.Queries
	config *config.Config
}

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

func (c *commands) run(s *state, cmd command) error {
	callback, ok := c.callbacks[cmd.name]
	if !ok {
		return fmt.Errorf("unknown command: %s", cmd.name)
	}
	return callback(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.callbacks[name] = f
}

func fetch_feed(ctx context.Context, feed_url string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		feed_url,
		nil,
	)
	if err != nil {
		return nil, err
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"unexpected status code: %d",
			res.StatusCode,
		)
	}

	var feed RSSFeed

	decoder := xml.NewDecoder(res.Body)

	err = decoder.Decode(&feed)
	if err != nil {
		return nil, err
	}

	return &feed, nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		return fmt.Errorf("usage: addfeed <name> <url>")
	}

	name := cmd.args[0]
	url := cmd.args[1]

	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	})
	if err != nil {
		return fmt.Errorf("error creating feed: %v", err)
	}

	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		UserID:    user.ID,
		FeedID:    feed.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	if err != nil {
		return fmt.Errorf("error creating feed follow: %v", err)
	}

	fmt.Printf("New feed added\n\n")
	fmt.Printf("Created at: %s\n", feed.CreatedAt)
	fmt.Printf("Updated at: %s\n", feed.UpdatedAt)
	fmt.Printf("Name: %s\n", feed.Name)
	fmt.Printf("URL: %s\n", feed.Url)
	fmt.Printf("User ID: %s\n", feed.UserID)
	return nil
}

func handlerAggregate(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("usage: agg <time_interval>")
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("invalid time interval")
	}

	fmt.Printf("Collecting feeds every %s\n", timeBetweenRequests)
	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		if err := scrapeFeeds(s); err != nil {
			fmt.Printf("error scraping feeds: %v\n", err)
		}
	}
}

func handlerBrowsePosts(s *state, cmd command, user database.User) error {
	posts, err := s.db.GetPostsForUserByName(context.Background(), user.Name)
	if err != nil {
		return fmt.Errorf("error getting posts: %v", err)
	}

	limit := 2
	if len(cmd.args) > 0 {
		limit, err = strconv.Atoi(cmd.args[0])
		if err != nil {
			return fmt.Errorf("invalid limit: %v", err)
		}
	}

	for i, post := range posts {
		if i >= limit {
			break
		}
		fmt.Printf("* %s (%s)\n", post.Title, post.Url)
	}

	return nil
}

func handlerFollowFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("usage: follow <feed_url>")
	}

	feed_url := cmd.args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), feed_url)
	if err != nil {
		return fmt.Errorf("feed does not exist")
	}

	feedfollow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		UserID:    user.ID,
		FeedID:    feed.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	if err != nil {
		return fmt.Errorf("error following feed: %v", err)
	}

	fmt.Printf("User %s is now following feed: %s\n", feedfollow.UserName, feedfollow.FeedName)
	return nil
}

func handlerGetAllFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetAllFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("error getting feeds: %v", err)
	}

	for _, feed := range feeds {
		fmt.Printf("* %s (%s) by %s\n", feed.Name, feed.Url, feed.Name_2)
	}

	return nil
}

func handlerGetCurrentUserFeeds(s *state, cmd command, user database.User) error {
	feedFollows, err := s.db.GetFeedFollowsByUserName(context.Background(), s.config.CurrentUserName)
	if err != nil {
		return fmt.Errorf("error getting feeds: %v", err)
	}

	for _, feedFollow := range feedFollows {
		fmt.Printf("* %s\n", feedFollow.FeedName)
	}

	return nil
}

func handlerGetUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("error getting users: %v", err)
	}

	for _, user := range users {
		fmt.Printf("* %s", user.Name)
		if user.Name == s.config.CurrentUserName {
			fmt.Printf(" (current)")
		}
		fmt.Println()
	}

	return nil
}

func handlerHelp(s *state, cmd command) error {
	fmt.Println("Available commands:")
	fmt.Println("  No authentication required:")
	fmt.Println("    agg <time_interval> - Collect feeds every time interval (e.g. 1m, 30s)")
	fmt.Println("    feeds - List all available feeds")
	fmt.Println("    help - Show this help message")
	fmt.Println("    login <username> - Log in as a user")
	fmt.Println("    register <username> - Register a new user and log in")
	fmt.Println("    reset - Reset all users (for testing purposes)")
	fmt.Println("    users - List all users")
	fmt.Println("    version - Show version information")
	fmt.Println("  Authentication required:")
	fmt.Println("    addfeed <name> <url> - Add a new feed")
	fmt.Println("    browse [limit] - Browse posts from followed feeds (default limit: 2)")
	fmt.Println("    follow <feed_url> - Follow a feed by URL")
	fmt.Println("    following - List followed feeds")
	fmt.Println("    unfollow <feed_url> - Unfollow a feed by URL")
	return nil
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("usage: login <username>")
	}

	_, err := s.db.GetUserByName(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("user does not exist")
	}

	err = s.config.SetUser(cmd.args[0])
	if err != nil {
		return fmt.Errorf("error setting user: %v", err)
	}

	fmt.Printf("Logged in as %s\n", s.config.CurrentUserName)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("usage: register <username>")
	}

	_, err := s.db.GetUserByName(context.Background(), cmd.args[0])
	if err == nil {
		return fmt.Errorf("user already exists")
	}

	_, err = s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
	})
	if err != nil {
		return fmt.Errorf("error creating user: %v", err)
	}

	fmt.Printf("Registered as %s\n", cmd.args[0])

	err = s.config.SetUser(cmd.args[0])
	if err != nil {
		return fmt.Errorf("error setting user: %v", err)
	}

	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.Reset(context.Background())
	if err != nil {
		return fmt.Errorf("error resetting users: %v", err)
	}

	fmt.Println("Users reset")
	return nil
}

func handlerUnfollowFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("usage: unfollow <feed_url>")
	}

	feed_url := cmd.args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), feed_url)
	if err != nil {
		return fmt.Errorf("feed does not exist")
	}

	err = s.db.DeleteFeedFollowsByUserIDAndFeedID(context.Background(), database.DeleteFeedFollowsByUserIDAndFeedIDParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("error unfollowing feed: %v", err)
	}

	fmt.Printf("User %s is no longer following feed: %s\n", user.Name, feed.Name)
	return nil
}

func handlerVersion(s *state, cmd command) error {
	fmt.Println("gator version " + version)
	return nil
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUserByName(context.Background(), s.config.CurrentUserName)
		if err != nil {
			return fmt.Errorf("user does not exist")
		}

		return handler(s, cmd, user)
	}
}

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("error getting next feed to fetch: %v", err)
	}

	fmt.Printf("Fetching feed: %s\n", feed.Name)

	fetchedFeed, err := fetch_feed(context.Background(), feed.Url)
	if err != nil {
		return fmt.Errorf("error fetching feed: %v", err)
	}

	err = s.db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{
		LastFetchedAt: sql.NullTime{
			Time:  time.Now(),
			Valid: true,
		},
		ID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("error marking feed as fetched: %v", err)
	}

	for _, item := range fetchedFeed.Channel.Item {
		var pubDate sql.NullTime
		if t, err := time.Parse("Mon, 02 Jan 2006 15:04:05 -0700", item.PubDate); err != nil {
			fmt.Printf("error parsing pubDate, setting to null")
		} else {
			pubDate = sql.NullTime{
				Time:  t,
				Valid: true,
			}
		}
		_, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       html.UnescapeString(item.Title),
			Url:         item.Link,
			Description: html.UnescapeString(item.Description),
			PublishedAt: pubDate,
			FeedID:      feed.ID,
		})
		if err != nil {
			if !strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				fmt.Printf("error creating post: %v\n", err)
			}
			continue
		}
		fmt.Printf("Post created: %s\n", item.Title)
	}

	return nil
}

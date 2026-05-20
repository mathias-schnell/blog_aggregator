# Gator - The Blog Aggregator

Gator is a demo program that creates a database of users and the RSS feeds that they follow. It will also scan these feeds and copy the content into the database for later browsing.

### Requirements

- Go
- PostgresSQL

### How to Install

> go install github.com/mathias-schnell/blog_aggregator/cmd/gator@latest

### Some Example Commands

> gator agg <time_interval> - Collect feeds every time interval (e.g. 1m, 30s)
> gator feeds - List all available feeds
> gator help - Show this help message
> gator login <username> - Log in as a user
> gator register <username> - Register a new user and log in
> gator reset - Reset all users (for testing purposes)
> gator users - List all users
> gator version - Show version information
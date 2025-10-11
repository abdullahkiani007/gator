# Gator 🐊 - A CLI Blog Aggregator

Gator is a command-line RSS feed aggregator built in Go that helps you keep track of your favorite blogs, news sites, and podcasts all in one place.

## Features

- Add and manage RSS feeds from your favorite websites
- Store posts in PostgreSQL database for easy access
- Follow/unfollow feeds from other users
- View post summaries with links to full content
- Automatic feed aggregation at customizable intervals
- Simple CLI interface for seamless interaction

## Prerequisites

- Go 1.21 or later
- PostgreSQL 14.0 or later
- Git

## Installation

1. Clone the repository:

```bash
git clone https://github.com/abdullahkiani007/gator.git
cd gator
```

2. Install dependencies:

```bash
go mod download
```

3. Set up the database:

```bash
psql -U postgres
CREATE DATABASE gator;
```

4. Run migrations:

```bash
goose postgres "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable" Up
```

5. Build and install:

```bash
go build -o gator
sudo mv gator /usr/local/bin/
```

## Commands

### User Management

```bash
# Register a new user
gator register <username>

# Login as existing user
gator login <username>
```

### Feed Management

```bash
# Add a new RSS feed
gator add <feed_name> <feed_url>

# Follow an existing feed
gator follow <feed_url>

# Unfollow a feed
gator unfollow <feed_url>

# List feeds you're following
gator following

# List all available feeds
gator feeds
```

### Content Aggregation

```bash
# Start feed aggregation (runs every <duration>)
gator agg <duration>
# Example: gator agg 1h  # Runs every hour
# Supported units: s (seconds), m (minutes), h (hours)

# View aggregated posts
gator posts
```

## Configuration

Gator stores its configuration in `~/.gatorconfig.json`:

```json
{
  "db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable",
  "current_user_name": "your_username"
}
```

### Environment Variables

```bash
DB_URL=postgres://postgres:postgres@localhost:5432/gator?sslmode=disable
```

## Development

### Directory Structure

```

├── internal/       # Private application code
│   ├── database/   # Database operations
│   └── config/     # Configuration management
├── sql/            # SQL migrations and queries
├── feed.go         # handles logic related to feed
├── posts.go         # handles logic related to posts
├── middleware.go   # Add user state to the handlers
├── command.go      # Handle abstraction to run and register commands
├── handler_rss.go  # handles the execution of commans related to rss feed
└── README.md
```

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Acknowledgments

- Built with ❤️ using Go
- Powered by PostgreSQL
- Uses [sqlc](https://sqlc.dev/) for type-safe SQL
- Uses [goose](https://github.com/pressly/goose) for migrations

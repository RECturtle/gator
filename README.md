# Gator

Gator is a CLI tool for aggregating and browsing RSS feeds. Follow your favorite blogs and news sources, and read their latest posts right from your terminal.

## Prerequisites

- [Go](https://golang.org/dl/) (1.25+)
- [PostgreSQL](https://www.postgresql.org/download/)

Make sure Postgres is running before using Gator.

## Installation

```bash
go install github.com/recturtle/gator@latest
```

## Configuration

Create a config file at `~/.gatorconfig.json` with your Postgres connection string:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable"
}
```

Replace `username` and `password` with your Postgres credentials. You'll also need to create the `gator` database:

```bash
createdb gator
```

Then run the database migrations:

```bash
goose -dir sql/schema postgres "your_connection_string" up
```

## Usage

```bash
# Register a new user
gator register <name>

# Login as an existing user
gator login <name>

# Add an RSS feed
gator addfeed <name> <url>

# List all feeds
gator feeds

# Follow a feed
gator follow <feed_url>

# See feeds you're following
gator following

# Unfollow a feed
gator unfollow <feed_url>

# Start the aggregator (fetches new posts on an interval)
gator agg <duration>   # e.g. gator agg 30s, gator agg 5m

# Browse your latest posts
gator browse           # defaults to 2 posts
gator browse <limit>   # e.g. gator browse 10
```

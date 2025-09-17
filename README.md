# Gator - RSS Feed Aggregator

A simple command-line RSS feed aggregator built with Go and PostgreSQL.

## Prerequisites

- **Go** (1.24.6 or later)
- **PostgreSQL** database

## Installation

Install the CLI tool using Go:

```bash
go install github.com/spiron09/gator@latest
```

## Setup

1. Create a `.gatorconfig.json` file in your home directory:

```json
{
  "db_url": "postgres://username:password@localhost/dbname?sslmode=disable"
}
```

2. Set up your PostgreSQL database and update the `db_url` with your connection string.

## Usage

### Basic Commands

- `gator register <username>` - Create a new user account
- `gator login <username>` - Login as an existing user
- `gator users` - List all users
- `gator reset` - Reset the database

### Feed Management

- `gator addfeed <name> <url>` - Add a new RSS feed
- `gator feeds` - List all feeds
- `gator follow <feed_name>` - Follow a feed
- `gator following` - Show feeds you're following
- `gator unfollow <feed_name>` - Unfollow a feed

### Content

- `gator agg <time_between_reqs>` - Fetch posts from feeds (e.g., "1m", "30s")
- `gator browse [limit]` - Browse recent posts

## Example

```bash
gator register john
gator addfeed techcrunch https://techcrunch.com/feed/
gator follow techcrunch
gator agg 30s
gator browse 10
```

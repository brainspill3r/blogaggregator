# Gator - RSS Feed Aggregator CLI

Gator is a command-line RSS feed aggregator that allows you to manage RSS feeds, follow your favorite blogs, and organize feed content in a structured database. Built with Go and PostgreSQL.

## Features

- 📰 **RSS Feed Management**: Add, list, and manage RSS feeds
- 👥 **Multi-User Support**: Register users and switch between accounts
- 🔄 **Feed Following**: Follow and unfollow feeds from different users
- 📖 **Feed Parsing**: Fetch and parse RSS feeds from any URL
- 💾 **Database Storage**: Persistent storage using PostgreSQL
- 🔒 **User Authentication**: Simple user management system

## Prerequisites

Before using Gator, ensure you have the following installed:

### Required Software

1. **Go** (version 1.19 or later)
   - Download from [golang.org](https://golang.org/download/)
   - Verify installation: `go version`

2. **PostgreSQL** (version 12 or later)
   - Download from [postgresql.org](https://www.postgresql.org/download/)
   - Verify installation: `psql --version`

3. **Git** (for cloning and version control)
   - Download from [git-scm.com](https://git-scm.com/downloads)

### Additional Dependencies

The project uses these tools which you'll need to install:

```bash
# Install goose for database migrations
go install github.com/pressly/goose/v3/cmd/goose@latest

# Install sqlc for generating Go code from SQL
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

## Installation

### Option 1: Install from Source

1. **Clone the repository:**
   ```bash
   git clone https://github.com/yourusername/gator.git
   cd gator
   ```

2. **Install the CLI:**
   ```bash
   go install .
   ```

3. **Verify installation:**
   ```bash
   gator --help
   ```

### Option 2: Install Directly

```bash
go install github.com/yourusername/gator@latest
```

## Setup

### 1. Database Setup

1. **Create a PostgreSQL database:**
   ```sql
   createdb gator
   ```

2. **Set up your database URL** (replace with your actual credentials):
   ```
   postgres://username:password@localhost:5432/gator?sslmode=disable
   ```

### 2. Configuration

Gator uses a configuration file stored at `~/.gatorconfig.json`. You can create this manually or let the program create it:

**Manual setup:**
```bash
mkdir -p ~/.gatorconfig.json
echo '{"db_url":"postgres://username:password@localhost:5432/gator?sslmode=disable","current_user_name":""}' > ~/.gatorconfig.json
```

**Or let gator create it on first run** - it will prompt you for database connection details.

### 3. Database Migrations

If you're running from source, apply the database migrations:

```bash
# From the project root directory
goose -dir sql/schema postgres "your-db-url-here" up
```

## Quick Start

### 1. Register a User
```bash
gator register alice
```

### 2. Add Your First Feed
```bash
gator addfeed "Boot.dev Blog" "https://www.wagslane.dev/index.xml"
```

### 3. List All Feeds
```bash
gator feeds
```

### 4. See What You're Following
```bash
gator following
```

### 5. Test Feed Parsing
```bash
gator agg
```

## Available Commands

| Command | Description | Usage |
|---------|-------------|-------|
| `register` | Create a new user account | `gator register <username>` |
| `login` | Switch to an existing user | `gator login <username>` |
| `users` | List all registered users | `gator users` |
| `reset` | Clear all data from database | `gator reset` |
| `addfeed` | Add a new RSS feed | `gator addfeed <name> <url>` |
| `feeds` | List all available feeds | `gator feeds` |
| `follow` | Follow a feed by URL | `gator follow <url>` |
| `unfollow` | Unfollow a feed by URL | `gator unfollow <url>` |
| `following` | Show feeds you're following | `gator following` |
| `agg` | Test RSS feed parsing | `gator agg` |

## Usage Examples

### User Management
```bash
# Register multiple users
gator register alice
gator register bob

# List all users (current user marked)
gator users
# Output:
# * alice (current)
# * bob

# Switch between users
gator login bob
```

### Feed Management
```bash
# Add feeds (automatically follows them)
gator addfeed "Hacker News" "https://hnrss.org/newest"
gator addfeed "Go Blog" "https://go.dev/blog/feed.atom"

# See all available feeds
gator feeds
# Output:
# * Name: Hacker News
# * URL: https://hnrss.org/newest  
# * User: alice
#
# * Name: Go Blog
# * URL: https://go.dev/blog/feed.atom
# * User: alice

# Follow feeds created by other users
gator follow "https://hnrss.org/newest"

# See your personal feed list
gator following

# Stop following a feed
gator unfollow "https://hnrss.org/newest"
```

### Development & Testing
```bash
# Reset database (useful for testing)
gator reset

# Test RSS parsing
gator agg
```

## Project Structure

```
gator/
├── README.md
├── go.mod
├── go.sum
├── main.go                 # Entry point and command registration
├── commands.go             # Command handling infrastructure  
├── handler_user.go         # User management handlers
├── handler_feed.go         # Feed management handlers
├── handler_agg.go          # RSS aggregation handlers
├── middleware.go           # Authentication middleware
├── rss.go                  # RSS parsing logic
├── sql/
│   ├── schema/            # Database migrations
│   │   ├── 001_users.sql
│   │   ├── 002_feeds.sql
│   │   └── 003_feed_follows.sql
│   └── queries/           # SQL queries
│       └── queries.sql
└── internal/
    ├── config/           # Configuration management
    └── database/         # Generated database code (sqlc)
```

## Architecture

### Database Schema

- **users**: User accounts with unique names
- **feeds**: RSS feeds with URLs and metadata  
- **feed_follows**: Many-to-many relationship between users and feeds

### Key Design Patterns

- **Middleware**: Authentication logic shared across protected commands
- **Repository Pattern**: Database operations abstracted through generated code
- **Command Pattern**: Each CLI command handled by dedicated functions

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Run tests (`go test ./...`)
5. Commit your changes (`git commit -m 'Add amazing feature'`)
6. Push to the branch (`git push origin feature/amazing-feature`)
7. Open a Pull Request

## Development

### Running from Source
```bash
# Clone and setup
git clone https://github.com/yourusername/gator.git
cd gator
go mod download

# Run migrations  
goose -dir sql/schema postgres "your-db-url" up

# Generate code from SQL
sqlc generate

# Run in development mode
go run . <command>

# Build for production
go build -o gator
./gator <command>
```

### Database Changes

1. Create migration: `goose -dir sql/schema create migration_name sql`
2. Edit the migration file
3. Apply migration: `goose -dir sql/schema postgres "db-url" up`
4. Update queries in `sql/queries/queries.sql`
5. Regenerate Go code: `sqlc generate`

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built as part of the [Boot.dev](https://boot.dev) backend development course
- RSS parsing inspired by the Go standard library examples
- Database patterns following Go best practices

---

**Happy RSS aggregating! 🚀**
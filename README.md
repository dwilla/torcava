# Torcava

A Go server with Templ templates, HTTPS, live reload, and SQLite database with GORM ORM.

## Development

To start the development server with live reload:

```bash
./airtempl.sh
```

This will:
1. Start Air to watch for file changes
2. Auto-generate Templ templates
3. Rebuild the app on changes
4. Start a proxy server with live reload

Visit `https://localhost:3000` in your browser.

The page will automatically reload when you make changes to:
- `.templ` files
- `.go` files

## SSL Setup

SSL certificates are already generated in the `certs/` directory using mkcert. If you need to regenerate them:

```bash
# Install mkcert (if not already installed)
brew install mkcert

# Install the local CA
mkcert -install

# Generate certificates
cd certs
mkcert localhost 127.0.0.1 ::1
```

To disable SSL and use HTTP instead, set the environment variable:
```bash
export USE_SSL=false
```

## Manual Build

```bash
# Generate templ templates
templ generate

# Build the app
go build -o ./tmp/main .

# Build the proxy
go build -o ./tmp/proxy ./cmd/proxy

# Run the main app
./tmp/main

# Run the proxy (in a separate terminal)
./tmp/proxy
```

## Database

The project uses SQLite with GORM ORM. The database is automatically initialized on startup.

### Example Usage

```go
import "github.com/dwilla/torcava/database"

// Create a user
user, err := database.CreateUser("John Doe", "john@example.com")

// Get user by ID
user, err := database.GetUserByID(1)

// Get user by email
user, err := database.GetUserByEmail("john@example.com")

// Get all users
users, err := database.GetAllUsers()

// Update a user
user.Name = "Jane Doe"
err := database.UpdateUser(user)

// Delete a user (soft delete)
err := database.DeleteUser(1)

// Direct GORM access
db := database.GetDB()
db.Where("name LIKE ?", "%John%").Find(&users)
```

### Adding New Models

1. Create your model in `database/models.go`:
```go
type Post struct {
    ID        uint           `gorm:"primarykey" json:"id"`
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
    
    Title   string `gorm:"type:varchar(200);not null" json:"title"`
    Content string `gorm:"type:text" json:"content"`
    UserID  uint   `json:"user_id"`
}
```

2. Add it to auto-migration in `database/database.go`:
```go
err := DB.AutoMigrate(
    &User{},
    &Post{}, // Add your new model here
)
```

## Configuration

Environment variables:
- `PORT` - Main app port (default: `8080`)
- `PROXY_PORT` - Proxy port (default: `3000`)
- `USE_SSL` - Enable HTTPS (default: `true`)
- `SSL_CERT_PATH` - SSL certificate path (default: `certs/localhost+2.pem`)
- `SSL_KEY_PATH` - SSL key path (default: `certs/localhost+2-key.pem`)
- `DB_PATH` - SQLite database path (default: `torcava.db`)

## Ports

- Main app: `https://localhost:8080`
- Proxy with live reload: `https://localhost:3000`

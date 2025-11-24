# Torcava

A Go server for the Truth or Consequences Audio Visual Alliance with Templ templates, HTTPS, live reload, SQLite database with GORM ORM, and Stripe integration for ticket sales.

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

## Database

The project uses SQLite with GORM ORM and golang-migrate CLI for versioned migrations.

### Migrations

The project uses versioned SQL migrations stored in `database/migrations/`. Migrations are managed via the golang-migrate CLI tool.

### Features

- 🛒 Shopping cart with session management
- 💳 Stripe Checkout integration
- 📧 Customer email collection
- ✅ Order confirmation page
- 🔔 Webhook support for payment status updates
- 📊 Order tracking in SQLite database



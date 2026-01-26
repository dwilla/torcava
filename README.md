# Torcava

## Access

**IP address:**
23.147.228.10

**Server Provider:**
https://portal.639cloud.com/login

Query for checking ticket totals:
```
SELECT COUNT(*) as total_tickets_sold
FROM tickets t
INNER JOIN orders o ON t.order_id = o.id
WHERE o.status IN ('paid', 'cash_paid')
  AND t.deleted_at IS NULL
  AND o.deleted_at IS NULL;
```

```
SELECT t.ticket_number, o.customer_name FROM tickets t INNER JOIN orders o ON t.order_id = o.id INNER JOIN events e ON t.event_id = e.id WHERE o.status IN ('paid', 'cash_paid') AND t.deleted_at IS NULL AND o.deleted_at IS NULL ORDER BY t.ticket_number ASC;
```
```
```

## Development

```
./airtempl.sh
```

This will:
1. Start Air to watch for file changes
2. Auto-generate Templ templates
3. Rebuild the app on changes
4. Start a proxy server with live reload

The page will automatically reload when you make changes to:
- `.templ` files
- `.go` files

## Database

The project uses SQLite with GORM ORM and golang-migrate CLI for versioned migrations.

### Migrations

The project uses versioned SQL migrations stored in `database/migrations/`. Migrations are managed via the golang-migrate CLI tool.


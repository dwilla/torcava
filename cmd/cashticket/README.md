# Cash Ticket CLI Tool

A command-line tool for processing cash ticket sales for TorCava events.

## Overview

This CLI tool allows on-site ticket processing for cash purchases. It creates orders with `status: "cash_paid"`, generates unique ticket numbers, and optionally sends email confirmations to customers.

## Features

- ✅ Creates cash orders separate from online Stripe payments
- ✅ Generates unique 4-digit ticket numbers (1000-9999 range)
- ✅ Transaction-safe database operations (rollback on error)
- ✅ Optional email confirmation (only sends if email provided)
- ✅ Interactive or flag-based operation modes
- ✅ Supports 1-10 tickets per transaction
- ✅ Uses advance pricing from database

## Installation

### Development Usage

From the repository root:

```bash
go run cmd/cashticket/main.go [flags]
```

### Production Deployment

**Important:** Because this tool uses SQLite (which requires CGO), you need to build the binary directly on your production server, not cross-compile from your local machine.

#### Option 1: Build on Production Server (Recommended)

SSH into your production server and build there:

```bash
# SSH to server
ssh user@your-server
cd /var/www/torcava  # or wherever your code is

# Build the binary (Go must be installed on server)
go build -o cashticket cmd/cashticket/main.go

# Test it
./cashticket --name "Test Customer" --quantity 1
```

#### Option 2: Deploy Source and Build Script

If Go is installed on production, you can create a simple deploy script:

```bash
# On your local machine - push code to production
git push origin main

# On production server
cd /var/www/torcava
git pull
go build -o cashticket cmd/cashticket/main.go
```

#### Option 3: Use Docker (Advanced)

If you prefer Docker, you can build in a Linux container:

```bash
docker run --rm -v "$PWD":/app -w /app golang:1.24 go build -o cashticket cmd/cashticket/main.go
```

Optional: Add to PATH for easier access:

```bash
sudo mv cashticket /usr/local/bin/
# Now you can run from anywhere: cashticket --name "Customer"
```

## Usage

### Interactive Mode (Default)

Run without flags to enter interactive mode:

```bash
./cashticket
```

You'll be prompted for:
- Customer name (required)
- Customer email (optional - press Enter to skip)
- Number of tickets (1-10)
- Event ID (default: 1)

### Flag Mode

Provide all information via command-line flags:

```bash
# With email
./cashticket --name "John Doe" --email "john@example.com" --quantity 2

# Without email (no confirmation sent)
./cashticket --name "Jane Smith" --quantity 1

# With custom event ID
./cashticket --name "Bob Johnson" --quantity 3 --event-id 1
```

### Available Flags

| Flag | Description | Default | Required |
|------|-------------|---------|----------|
| `--name` | Customer name | - | Yes (or interactive) |
| `--email` | Customer email | - | No |
| `--quantity` | Number of tickets (1-10) | - | Yes (or interactive) |
| `--event-id` | Event ID | 1 | No |
| `--db-path` | Database file path | `torcava.db` | No |
| `--env-file` | Path to .env file | `.env` | No |

## Configuration

The CLI tool uses the same `.env` file as the main TorCava application:

- **BREVO_KEY** - API key for sending email confirmations
- **BREVO_SENDER_EMAIL** - Sender email address
- **BREVO_SENDER_NAME** - Sender name (defaults to "TorCava")
- **DB_PATH** - Database path (defaults to "torcava.db")

The CLI will work without email configuration, but email confirmations will be skipped.

## Output

After successfully creating an order, the CLI displays:

```
=================================
✓ Cash Ticket Order Created Successfully!
=================================

Order Details:
  Order ID: 14
  Customer: Bob Johnson
  Email: bob@example.com
  Event: TorChestra
  Quantity: 2 ticket(s)
  Total: $16.00

Your Ticket Numbers:
┌────────────┐
│    5234    │
└────────────┘
┌────────────┐
│    7891    │
└────────────┘

✉  Email confirmation sent to bob@example.com

Write these numbers on the physical tickets.
```

## Database Structure

Cash orders are stored with:
- `status: "cash_paid"` (distinguishes from Stripe "paid" orders)
- `stripe_session_id: NULL` (no Stripe session)
- `customer_email: "cash@torcava.local"` (if no email provided)

Tickets use the same 1000-9999 number range as online tickets, with database-enforced uniqueness.

## Error Handling

The CLI handles errors gracefully:

- **Invalid quantity** - Must be between 1 and 10
- **Event not found** - Verifies event exists before creating order
- **Database errors** - All operations wrapped in transaction (rollback on error)
- **Email failures** - Warns but doesn't fail the transaction
- **Missing config** - Works without BREVO_KEY (skips email)

## Examples

**Quick cash sale with email:**
```bash
./cashticket --name "Alice Cooper" --email "alice@example.com" --quantity 2
```

**Cash sale without email:**
```bash
./cashticket --name "Bob Dylan" --quantity 1
```

**Interactive mode:**
```bash
./cashticket
# Prompts for all inputs with confirmation
```

**Custom database path:**
```bash
./cashticket --name "Customer" --quantity 1 --db-path /custom/path/torcava.db
```

## Troubleshooting

### "UNIQUE constraint failed: orders.stripe_session_id"

This error should not occur if using the latest version. The CLI uses `GORM.Omit()` to insert NULL for Stripe fields.

### "Event not found"

Verify the event exists in the database:
```bash
sqlite3 torcava.db "SELECT id, name FROM events WHERE deleted_at IS NULL;"
```

### "Failed to send email confirmation"

The CLI will continue and create the ticket even if email fails. Check:
- `BREVO_KEY` is set in `.env`
- `BREVO_SENDER_EMAIL` is set in `.env`
- Brevo API key is valid and has correct permissions

### Email confirmation not sending

If no email is provided, the CLI will skip sending confirmation. This is expected behavior for cash-only transactions.

## Development

To modify the CLI:

1. Edit `cmd/cashticket/main.go`
2. Test locally: `go run cmd/cashticket/main.go --name "Test" --quantity 1`
3. Rebuild binary: `go build -o cashticket cmd/cashticket/main.go`
4. Deploy to production

## Safety Features

- ✅ Transaction-safe database operations
- ✅ No schema changes required
- ✅ Doesn't affect online ticket sales
- ✅ Unique ticket number collision detection
- ✅ Email failures don't block ticket creation
- ✅ Input validation (quantity, event existence)
- ✅ Confirmation prompt before creating order

## License

Part of the TorCava event management system.

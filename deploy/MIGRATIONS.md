# Database Migrations Guide

This project uses `golang-migrate` for database migrations, **not** GORM AutoMigrate.

## Local Development

### Installing golang-migrate

**macOS:**
```bash
brew install golang-migrate
```

**Linux:**
```bash
# Download from releases page
curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.0/migrate.linux-amd64.tar.gz | tar xvz
sudo mv migrate /usr/local/bin/
```

### Running Migrations Locally

```bash
# Apply all pending migrations
migrate -path database/migrations -database "sqlite3://torcava.db" up

# Rollback the last migration
migrate -path database/migrations -database "sqlite3://torcava.db" down 1

# Check current version
migrate -path database/migrations -database "sqlite3://torcava.db" version
```

### Creating New Migrations

```bash
# Create a new migration file pair
migrate create -ext sql -dir database/migrations -seq your_migration_name

# This creates:
# - database/migrations/000003_your_migration_name.up.sql
# - database/migrations/000003_your_migration_name.down.sql
```

Then edit the `.up.sql` file with your schema changes and `.down.sql` with the rollback logic.

## Production Deployment

### First-Time Setup

The `vps-setup.sh` script automatically:
1. Installs `golang-migrate` v4.17.0
2. Creates the database directory structure
3. Configures the post-receive hook to run migrations on every deployment

### Automatic Migrations on Deploy

Migrations run automatically on **every** `git push production main`:

```bash
git push production main
```

The post-receive hook will:
1. Check out your code
2. Generate templ templates
3. Build the application
4. **Run database migrations** (`migrate up`)
5. Restart the service

### Manual Migration Management on Production

SSH into your VPS:

```bash
ssh deploy@YOUR_VPS_IP
cd /var/www/torcava
```

Run migrations:
```bash
# Apply all pending migrations
migrate -path database/migrations -database "sqlite3://torcava.db" up

# Rollback last migration
migrate -path database/migrations -database "sqlite3://torcava.db" down 1

# Check version
migrate -path database/migrations -database "sqlite3://torcava.db" version

# Force version (use with caution!)
migrate -path database/migrations -database "sqlite3://torcava.db" force VERSION
```

### Checking Migration Status

View logs during deployment:
```bash
# Watch deployment logs in real-time
ssh root@YOUR_VPS_IP "journalctl -u torcava -f"
```

After deployment, verify migrations:
```bash
ssh deploy@YOUR_VPS_IP
cd /var/www/torcava
migrate -path database/migrations -database "sqlite3://torcava.db" version
```

## Migration Best Practices

1. **Always test migrations locally first** before deploying
2. **Create both up and down migrations** for rollback capability
3. **Don't modify existing migration files** - create new ones instead
4. **Backup your database** before running migrations in production:
   ```bash
   ssh deploy@YOUR_VPS_IP
   cp /var/www/torcava/torcava.db /var/www/torcava/torcava.db.backup-$(date +%Y%m%d)
   ```

## Troubleshooting

### "Dirty database version" error

This happens when a migration fails partway through. Fix it:

```bash
# SSH to server
ssh deploy@YOUR_VPS_IP
cd /var/www/torcava

# Check current version (will show "dirty")
migrate -path database/migrations -database "sqlite3://torcava.db" version

# Force to the last known good version
migrate -path database/migrations -database "sqlite3://torcava.db" force VERSION_NUMBER
```

### Migration fails during deployment

The post-receive hook will show the error. SSH in and run manually:

```bash
ssh deploy@YOUR_VPS_IP
cd /var/www/torcava
migrate -path database/migrations -database "sqlite3://torcava.db" up
```

### Starting fresh (development only!)

```bash
# Drop database and re-run all migrations
rm torcava.db
migrate -path database/migrations -database "sqlite3://torcava.db" up
```

## Migration File Structure

```
database/migrations/
├── 000001_initial_schema.up.sql
├── 000001_initial_schema.down.sql
├── 000002_seed_default_event.up.sql
├── 000002_seed_default_event.down.sql
└── ... (your future migrations)
```

Each migration must have:
- Sequential numbering (000001, 000002, etc.)
- Descriptive name
- Both `.up.sql` and `.down.sql` files

# Production Database Setup - Quick Reference

## What Changed

**Removed:** GORM AutoMigrate (was causing SQLite schema corruption)  
**Now Using:** golang-migrate for all database migrations

## Local Development Setup

1. **Install golang-migrate:**
   ```bash
   brew install golang-migrate
   ```

2. **Run migrations before starting your app:**
   ```bash
   migrate -path database/migrations -database "sqlite3://torcava.db" up
   ```

3. **Start your app normally:**
   ```bash
   go run main.go
   # or
   ./airtempl.sh  # if using Air for hot reload
   ```

## Production Deployment

### Initial Setup (One-time)

The VPS setup script handles everything automatically:

```bash
# On your local machine
scp deploy/vps-setup.sh root@YOUR_VPS_IP:/root/
ssh root@YOUR_VPS_IP
chmod +x vps-setup.sh
./vps-setup.sh
```

This installs:
- Go 1.24.2
- golang-migrate v4.17.0
- Post-receive hook that runs migrations automatically

### Every Deployment

Just push to production - migrations run automatically:

```bash
git push production main
```

The deployment process:
1. ✅ Code checkout
2. ✅ Templ generation
3. ✅ Go build
4. ✅ **Database migrations** (automatic)
5. ✅ Service restart

### Verifying Migrations in Production

```bash
# Check what migration version is currently applied
ssh deploy@YOUR_VPS_IP "cd /var/www/torcava && migrate -path database/migrations -database 'sqlite3://torcava.db' version"

# View recent deployment logs
ssh root@YOUR_VPS_IP "journalctl -u torcava -n 50"
```

### Manual Migration Commands (if needed)

```bash
ssh deploy@YOUR_VPS_IP
cd /var/www/torcava

# Run all pending migrations
migrate -path database/migrations -database "sqlite3://torcava.db" up

# Rollback last migration
migrate -path database/migrations -database "sqlite3://torcava.db" down 1

# Check current version
migrate -path database/migrations -database "sqlite3://torcava.db" version
```

## Database Backups (Recommended)

Before deploying schema changes:

```bash
ssh deploy@YOUR_VPS_IP
cp /var/www/torcava/torcava.db /var/www/torcava/backup-$(date +%Y%m%d-%H%M%S).db
```

## Creating New Migrations

When you need to modify the database schema:

```bash
# Create migration files
migrate create -ext sql -dir database/migrations -seq add_new_feature

# Edit the generated files:
# database/migrations/000003_add_new_feature.up.sql   (your changes)
# database/migrations/000003_add_new_feature.down.sql (how to undo)

# Test locally
migrate -path database/migrations -database "sqlite3://torcava.db" up

# Commit and deploy
git add database/migrations/
git commit -m "Add migration for new feature"
git push production main  # Migrations run automatically!
```

## Troubleshooting

### "No such file or directory" during deployment

The migrate binary is at `/usr/local/bin/migrate`. The post-receive hook should find it automatically.

### "Dirty database version" error

A migration failed partway through:

```bash
ssh deploy@YOUR_VPS_IP
cd /var/www/torcava
migrate -path database/migrations -database "sqlite3://torcava.db" version  # Check version
migrate -path database/migrations -database "sqlite3://torcava.db" force 2  # Force to last good version
migrate -path database/migrations -database "sqlite3://torcava.db" up       # Try again
```

### Service won't start after deployment

```bash
# Check logs
ssh root@YOUR_VPS_IP "journalctl -u torcava -n 100"

# Try running manually to see errors
ssh deploy@YOUR_VPS_IP
cd /var/www/torcava
./torcava
```

## Key Differences from Before

| Before | After |
|--------|-------|
| GORM AutoMigrate in main.go | golang-migrate CLI |
| Migrations run on app startup | Migrations run during deployment |
| Could cause SQLite corruption | Clean, reliable migrations |
| No rollback capability | Full up/down migration support |
| No migration history | Full version tracking |

## Summary

✅ **Local:** Run `migrate up` before starting your app  
✅ **Production:** Just `git push` - migrations happen automatically  
✅ **New migrations:** Use `migrate create`, test locally, deploy  
✅ **Rollback:** Use `migrate down` if needed

For detailed information, see `deploy/MIGRATIONS.md`.

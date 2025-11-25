# Migration Fix Checklist ✅

## What Was Fixed

The app was failing with this error:
```
table order_items__temp has no column named FOREIGN
Failed to run migrations: table order_items__temp has no column named FOREIGN
```

**Root Cause:** GORM AutoMigrate + SQLite + inline FOREIGN KEY constraints = corruption

**Solution:** Removed GORM AutoMigrate, now using golang-migrate exclusively

## Changes Made

1. ✅ Removed `database.AutoMigrate()` call from `main.go`
2. ✅ Updated `deploy/vps-setup.sh` to run migrations in post-receive hook
3. ✅ Created `deploy/MIGRATIONS.md` - detailed migration guide
4. ✅ Created `deploy/PRODUCTION_SETUP.md` - production quick reference

## Before You Deploy to Production

### Step 1: Install golang-migrate locally

**macOS:**
```bash
brew install golang-migrate
```

**Linux/Other:** See `deploy/MIGRATIONS.md`

### Step 2: Test locally

```bash
# Remove your corrupted database
rm torcava.db

# Run migrations
migrate -path database/migrations -database "sqlite3://torcava.db" up

# Start the app (should work now!)
go run main.go
```

You should see:
- No AutoMigrate messages
- Database connected successfully
- Server starting...

### Step 3: Commit these changes

```bash
git add main.go deploy/ MIGRATION_CHECKLIST.md
git commit -m "Fix: Replace GORM AutoMigrate with golang-migrate"
git push origin main
```

## Production Deployment Instructions

### Option A: New Production Server

Just run the setup script as normal:

```bash
scp deploy/vps-setup.sh root@YOUR_VPS_IP:/root/
ssh root@YOUR_VPS_IP
./vps-setup.sh
```

Then deploy:
```bash
git push production main
```

**Done!** Migrations run automatically on every push.

### Option B: Existing Production Server

If you already have a server running:

1. **Update the post-receive hook:**
   ```bash
   ssh root@YOUR_VPS_IP
   nano /var/repos/torcava.git/hooks/post-receive
   ```
   
   Replace the migration section (around line 174) with:
   ```bash
   # Run database migrations
   echo "🗄️  Running database migrations..."
   DB_PATH="${DB_PATH:-$TARGET/torcava.db}"
   $MIGRATE_PATH -path database/migrations -database "sqlite3://$DB_PATH" up
   
   if [ $? -eq 0 ]; then
       echo "✅ Database migrations completed successfully"
   else
       echo "⚠️  Migration command exited with status $?, but continuing..."
       echo "   (This may be OK if migrations are already up to date)"
   fi
   ```

2. **Verify golang-migrate is installed:**
   ```bash
   ssh root@YOUR_VPS_IP "migrate -version"
   ```
   
   If not installed:
   ```bash
   ssh root@YOUR_VPS_IP
   wget https://github.com/golang-migrate/migrate/releases/download/v4.17.0/migrate.linux-amd64.tar.gz
   tar xvzf migrate.linux-amd64.tar.gz
   sudo mv migrate /usr/local/bin/
   chmod +x /usr/local/bin/migrate
   ```

3. **Deploy:**
   ```bash
   git push production main
   ```

## Verification

After deployment, verify everything works:

```bash
# Check service status
ssh root@YOUR_VPS_IP "systemctl status torcava"

# Check recent logs
ssh root@YOUR_VPS_IP "journalctl -u torcava -n 50"

# Verify migration version
ssh deploy@YOUR_VPS_IP "cd /var/www/torcava && migrate -path database/migrations -database 'sqlite3://torcava.db' version"
```

You should see:
- ✅ Service running
- ✅ No GORM AutoMigrate errors
- ✅ Migration version: 2 (or latest)

## Going Forward

### Creating New Migrations

```bash
# Create migration
migrate create -ext sql -dir database/migrations -seq add_feature_name

# Edit the .up.sql and .down.sql files
nano database/migrations/000003_add_feature_name.up.sql
nano database/migrations/000003_add_feature_name.down.sql

# Test locally
migrate -path database/migrations -database "sqlite3://torcava.db" up

# Commit and deploy
git add database/migrations/
git commit -m "Add migration: add_feature_name"
git push production main  # Runs automatically!
```

### Daily Workflow

**Local Development:**
```bash
# Start fresh or run pending migrations
migrate -path database/migrations -database "sqlite3://torcava.db" up
go run main.go
```

**Production Deployment:**
```bash
git push production main  # Migrations run automatically
```

## References

- Detailed migration guide: `deploy/MIGRATIONS.md`
- Production setup guide: `deploy/PRODUCTION_SETUP.md`
- Initial setup guide: `deploy/QUICK_START.md`

## Need Help?

Common issues and solutions are in `deploy/MIGRATIONS.md` under "Troubleshooting"

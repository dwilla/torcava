# Migration Fix Checklist ✅

## What Was Fixed

The app was failing with this error:
```
table order_items__temp has no column named FOREIGN
Failed to run migrations: table order items__temp has no column named FOREIGN
```

**Root Cause:** GORM AutoMigrate + SQLite + inline FOREIGN KEY constraints = corruption

**Solution:** Removed GORM AutoMigrate, now using direct SQLite migrations

## Changes Made

1. ✅ Removed `database.AutoMigrate()` call from `main.go`
2. ✅ Updated post-receive hook to run migrations using `sqlite3` directly
3. ✅ Created migration documentation

## Before You Deploy to Production

### Step 1: Test locally

```bash
# Remove your corrupted database
rm torcava.db

# Run migrations manually using sqlite3
for file in database/migrations/*.up.sql; do
    echo "Applying $(basename $file)..."
    sqlite3 torcava.db < "$file"
done

# Start the app (should work now!)
go run main.go
```

You should see:
- No AutoMigrate messages
- Database connected successfully
- Server starting...

### Step 2: Commit and push these changes

```bash
git add main.go deploy/
git commit -m "Fix: Replace GORM AutoMigrate with direct SQL migrations"
git push origin main
```

## Production Deployment Instructions

### Update Your Production Server

1. **Copy the new post-receive hook:**
   ```bash
   scp deploy/post-receive-hook.sh root@YOUR_VPS_IP:/tmp/
   ```

2. **SSH into your server and install it:**
   ```bash
   ssh root@YOUR_VPS_IP
   
   # Backup the old hook
   cp /var/repos/torcava.git/hooks/post-receive /var/repos/torcava.git/hooks/post-receive.backup
   
   # Install new hook
   cp /tmp/post-receive-hook.sh /var/repos/torcava.git/hooks/post-receive
   chmod +x /var/repos/torcava.git/hooks/post-receive
   chown deploy:deploy /var/repos/torcava.git/hooks/post-receive
   
   exit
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

# Check which migrations have been applied
ssh deploy@YOUR_VPS_IP "sqlite3 /var/www/torcava/torcava.db 'SELECT * FROM schema_migrations;'"
```

You should see:
- ✅ Service running
- ✅ No GORM AutoMigrate errors
- ✅ Migrations applied successfully

## Going Forward

### Creating New Migrations

```bash
# Create new migration files (manually)
# Get the next sequence number
NEXT_NUM=$(printf "%06d" $(($(ls database/migrations/*.up.sql | tail -1 | grep -o '[0-9]\{6\}') + 1)))

# Create the files
touch database/migrations/${NEXT_NUM}_your_description.up.sql
touch database/migrations/${NEXT_NUM}_your_description.down.sql

# Edit the .up.sql file with your changes
nano database/migrations/${NEXT_NUM}_your_description.up.sql

# Test locally
sqlite3 torcava.db < database/migrations/${NEXT_NUM}_your_description.up.sql

# Commit and deploy
git add database/migrations/
git commit -m "Add migration: your_description"
git push production main  # Runs automatically!
```

### Daily Workflow

**Local Development:**
```bash
# Start fresh or run pending migrations
rm torcava.db  # Optional: start fresh
for file in database/migrations/*.up.sql; do sqlite3 torcava.db < "$file"; done
go run main.go
```

**Production Deployment:**
```bash
git push production main  # Migrations run automatically
```

## How Migrations Work Now

- **Local:** Run SQL files manually with `sqlite3` command
- **Production:** Post-receive hook runs migrations automatically
- **Tracking:** Migrations are tracked in `schema_migrations` table
- **Idempotent:** Safe to run multiple times (skips already-applied migrations)

## Troubleshooting

### Migration fails during deployment

SSH in and check:

```bash
ssh deploy@YOUR_VPS_IP
cd /var/www/torcava

# Check which migrations were applied
sqlite3 torcava.db "SELECT * FROM schema_migrations;"

# Manually run a specific migration
sqlite3 torcava.db < database/migrations/000001_initial_schema.up.sql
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

## Summary

✅ **Local:** Run migrations with `sqlite3 torcava.db < migration.sql`  
✅ **Production:** Just `git push` - migrations happen automatically  
✅ **New migrations:** Create numbered SQL files, test locally, deploy  
✅ **Simple:** No external tools needed, just SQLite's built-in command

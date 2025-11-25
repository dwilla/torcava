#!/bin/bash
set -e

TARGET="/var/www/torcava"
GIT_DIR="/var/repos/torcava.git"
GO_PATH="/usr/local/go/bin/go"
DEPLOY_USER="deploy"
DEPLOY_HOME="/home/deploy"

echo "========================================="
echo "Deploying Torcava..."
echo "========================================="

# Checkout code
echo "📦 Checking out code to $TARGET..."
git --work-tree=$TARGET --git-dir=$GIT_DIR checkout -f main

cd $TARGET

# Set up PATH for deploy user's Go binaries
export PATH=$PATH:$DEPLOY_HOME/go/bin

# Generate templ files
echo "🎨 Generating templ templates..."
if command -v templ &> /dev/null; then
    templ generate
else
    echo "⚠️  templ not found in PATH, checking deploy user's go/bin..."
    if [ -f "$DEPLOY_HOME/go/bin/templ" ]; then
        $DEPLOY_HOME/go/bin/templ generate
    else
        echo "❌ templ not found! Please install it manually"
        exit 1
    fi
fi

# Verify templ files were generated
if ! ls templates/*_templ.go 1> /dev/null 2>&1; then
    echo "❌ No *_templ.go files found in templates/"
    exit 1
fi

echo "✅ Templ files generated successfully"

# Build application
echo "🔨 Building application..."
$GO_PATH build -o torcava .

if [ ! -f "torcava" ]; then
    echo "❌ Build failed! Binary not created."
    exit 1
fi

echo "✅ Build successful!"

# Run database migrations using sqlite3
echo "🗄️  Running database migrations..."
DB_PATH="${DB_PATH:-$TARGET/torcava.db}"

# Create migration tracking table if it doesn't exist
sqlite3 "$DB_PATH" "CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, applied_at DATETIME DEFAULT CURRENT_TIMESTAMP);"

# Function to check if migration was already applied
migration_applied() {
    local version=$1
    result=$(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM schema_migrations WHERE version = $version;")
    [ "$result" -eq 1 ]
}

# Function to apply migration
apply_migration() {
    local version=$1
    local file=$2
    
    if migration_applied $version; then
        echo "  ⏭️  Migration $version already applied, skipping..."
        return 0
    fi
    
    echo "  📝 Applying migration $version: $(basename $file)"
    
    # Read and execute the SQL file
    if sqlite3 "$DB_PATH" < "$file"; then
        # Record that migration was applied
        sqlite3 "$DB_PATH" "INSERT INTO schema_migrations (version) VALUES ($version);"
        echo "  ✅ Migration $version applied successfully"
        return 0
    else
        echo "  ❌ Migration $version failed!"
        return 1
    fi
}

# Apply all .up.sql migrations in order
if [ -d "database/migrations" ]; then
    migration_count=0
    applied_count=0
    
    for migration_file in database/migrations/*_*.up.sql; do
        if [ -f "$migration_file" ]; then
            # Extract version number (e.g., 000001 from 000001_initial_schema.up.sql)
            version=$(basename "$migration_file" | cut -d'_' -f1)
            version=$((10#$version))  # Convert to decimal (removes leading zeros)
            
            migration_count=$((migration_count + 1))
            
            if apply_migration $version "$migration_file"; then
                if ! migration_applied $version; then
                    echo "  ⚠️  Migration was just applied but not in tracking table"
                fi
                applied_count=$((applied_count + 1))
            else
                echo "❌ Migration failed, stopping deployment"
                exit 1
            fi
        fi
    done
    
    if [ $migration_count -eq 0 ]; then
        echo "  ⚠️  No migration files found in database/migrations/"
    else
        echo "✅ Processed $migration_count migration(s), applied $applied_count new migration(s)"
    fi
else
    echo "⚠️  No database/migrations directory found, skipping migrations"
fi

# Set proper permissions
chown $DEPLOY_USER:$DEPLOY_USER torcava
chown $DEPLOY_USER:$DEPLOY_USER torcava.db 2>/dev/null || true
chown -R $DEPLOY_USER:$DEPLOY_USER templates/
chmod +x torcava

# Restart service
echo "🔄 Restarting service..."
sudo systemctl restart torcava

# Check service status
sleep 2
if systemctl is-active --quiet torcava; then
    echo "✅ Service restarted successfully!"
    echo "========================================="
    echo "🚀 Deployment complete!"
    echo "========================================="
else
    echo "❌ Service failed to start!"
    echo "Last 20 log lines:"
    sudo journalctl -u torcava -n 20 --no-pager
    exit 1
fi

#!/bin/bash
set -e

echo "========================================="
echo "Torcava VPS Setup Script"
echo "========================================="
echo ""

# Configuration
DEPLOY_USER="deploy"
APP_NAME="torcava"
GIT_REPO_DIR="/var/repos/${APP_NAME}.git"
APP_DIR="/var/www/${APP_NAME}"
GO_VERSION="1.24.2"
MIGRATE_VERSION="4.17.0"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

echo_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

echo_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if running as root
if [ "$EUID" -ne 0 ]; then 
    echo_error "Please run as root (use sudo)"
    exit 1
fi

echo_info "Starting VPS setup for ${APP_NAME}..."
echo ""

# Update system
echo_info "Updating system packages..."
apt-get update
apt-get upgrade -y

# Install essential tools
echo_info "Installing essential tools..."
apt-get install -y \
    curl \
    wget \
    git \
    build-essential \
    ufw \
    nginx \
    certbot \
    python3-certbot-nginx

# Create deploy user if doesn't exist
if id "$DEPLOY_USER" &>/dev/null; then
    echo_warn "User $DEPLOY_USER already exists, skipping creation"
else
    echo_info "Creating deploy user..."
    adduser --disabled-password --gecos "" $DEPLOY_USER
    usermod -aG sudo $DEPLOY_USER
    echo_info "Deploy user created: $DEPLOY_USER"
fi

# Install Go
echo_info "Installing Go ${GO_VERSION}..."
if [ -d "/usr/local/go" ]; then
    echo_warn "Go already installed, removing old version..."
    rm -rf /usr/local/go
fi

wget -q https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz
tar -C /usr/local -xzf go${GO_VERSION}.linux-amd64.tar.gz
rm go${GO_VERSION}.linux-amd64.tar.gz

# Add Go to PATH for all users
if ! grep -q "/usr/local/go/bin" /etc/profile; then
    echo 'export PATH=$PATH:/usr/local/go/bin' >> /etc/profile
    echo 'export PATH=$PATH:/usr/local/go/bin' >> /home/$DEPLOY_USER/.bashrc
fi

export PATH=$PATH:/usr/local/go/bin
echo_info "Go installed: $(/usr/local/go/bin/go version)"

# Install golang-migrate
echo_info "Installing golang-migrate ${MIGRATE_VERSION}..."
wget -q https://github.com/golang-migrate/migrate/releases/download/v${MIGRATE_VERSION}/migrate.linux-amd64.tar.gz
tar xvzf migrate.linux-amd64.tar.gz
mv migrate /usr/local/bin/migrate
rm migrate.linux-amd64.tar.gz
chmod +x /usr/local/bin/migrate
echo_info "golang-migrate installed: $(migrate -version)"

# Set up bare git repository
echo_info "Setting up git repository at ${GIT_REPO_DIR}..."
mkdir -p $GIT_REPO_DIR
cd $GIT_REPO_DIR
git init --bare
chown -R $DEPLOY_USER:$DEPLOY_USER $GIT_REPO_DIR

# Create app directory
echo_info "Creating app directory at ${APP_DIR}..."
mkdir -p $APP_DIR
chown -R $DEPLOY_USER:$DEPLOY_USER $APP_DIR

# Copy post-receive hook
echo_info "Installing post-receive hook..."
cat > $GIT_REPO_DIR/hooks/post-receive << 'HOOK_EOF'
#!/bin/bash
set -e

TARGET="/var/www/torcava"
GIT_DIR="/var/repos/torcava.git"
GO_PATH="/usr/local/go/bin/go"
MIGRATE_PATH="/usr/local/bin/migrate"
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
        echo "❌ templ not found! Please install it manually:"
        echo "   su - deploy"
        echo "   /usr/local/go/bin/go install github.com/a-h/templ/cmd/templ@latest"
        exit 1
    fi
fi

# Verify templ files were generated
if ! ls templates/*_templ.go 1> /dev/null 2>&1; then
    echo "❌ No *_templ.go files found in templates/"
    echo "Templ generation may have failed!"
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
HOOK_EOF

chmod +x $GIT_REPO_DIR/hooks/post-receive
chown $DEPLOY_USER:$DEPLOY_USER $GIT_REPO_DIR/hooks/post-receive

# Install templ for the deploy user
echo_info "Installing templ for code generation..."
sudo -u $DEPLOY_USER bash -c 'export PATH=$PATH:/usr/local/go/bin && /usr/local/go/bin/go install github.com/a-h/templ/cmd/templ@latest'

# Add Go bin paths to deploy user's PATH permanently
echo_info "Configuring PATH for deploy user..."
if ! grep -q "go/bin" /home/$DEPLOY_USER/.bashrc; then
    echo 'export PATH=$PATH:/usr/local/go/bin:$HOME/go/bin' >> /home/$DEPLOY_USER/.bashrc
fi

# Verify templ was installed
if [ -f "/home/$DEPLOY_USER/go/bin/templ" ]; then
    echo_info "✅ templ installed successfully at /home/$DEPLOY_USER/go/bin/templ"
else
    echo_warn "⚠️  templ installation may have failed"
fi

# Create systemd service
echo_info "Creating systemd service..."
cat > /etc/systemd/system/${APP_NAME}.service << SERVICE_EOF
[Unit]
Description=Torcava Go Server
After=network.target

[Service]
Type=simple
User=$DEPLOY_USER
WorkingDirectory=$APP_DIR
ExecStart=$APP_DIR/$APP_NAME
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal

# Environment variables (override with EnvironmentFile)
Environment="USE_SSL=false"
Environment="PORT=8080"
Environment="DB_PATH=$APP_DIR/torcava.db"

# Load additional environment from .env file if it exists
EnvironmentFile=-$APP_DIR/.env

[Install]
WantedBy=multi-user.target
SERVICE_EOF

systemctl daemon-reload
systemctl enable $APP_NAME
echo_info "Systemd service created and enabled"

# Allow deploy user to restart service and view logs without password
echo_info "Configuring sudo permissions for service management..."
cat > /etc/sudoers.d/$APP_NAME << SUDO_EOF
$DEPLOY_USER ALL=(ALL) NOPASSWD: /bin/systemctl restart $APP_NAME
$DEPLOY_USER ALL=(ALL) NOPASSWD: /bin/systemctl status $APP_NAME
$DEPLOY_USER ALL=(ALL) NOPASSWD: /bin/systemctl start $APP_NAME
$DEPLOY_USER ALL=(ALL) NOPASSWD: /bin/systemctl stop $APP_NAME
$DEPLOY_USER ALL=(ALL) NOPASSWD: /bin/journalctl -u $APP_NAME*
SUDO_EOF
chmod 0440 /etc/sudoers.d/$APP_NAME

# Configure firewall
echo_info "Configuring firewall..."
ufw --force enable
ufw allow 22/tcp    # SSH
ufw allow 80/tcp    # HTTP
ufw allow 443/tcp   # HTTPS
ufw allow 8080/tcp  # App (if direct access needed)
ufw status
echo_info "Firewall configured"

# Create .env template
echo_info "Creating .env template..."
cat > $APP_DIR/.env << ENV_EOF
# Torcava Environment Variables
# Copy this file and fill in your values

# Stripe API Key
STRIPE_SECRET_KEY=sk_test_your_key_here

# Database Path
DB_PATH=$APP_DIR/torcava.db

# Server Configuration
USE_SSL=false
PORT=8080

# Add other environment variables as needed
ENV_EOF

chown $DEPLOY_USER:$DEPLOY_USER $APP_DIR/.env
chmod 600 $APP_DIR/.env

# Set up SSH key authorization for deploy user
echo_info "Configuring SSH access for deploy user..."
echo ""
echo "IMPORTANT: Copy your LOCAL machine's SSH public key and paste it here."
echo "Find it by running on your local machine: cat ~/.ssh/id_ed25519.pub"
echo ""
read -p "Paste your SSH public key (or press Enter to skip): " SSH_PUBLIC_KEY

if [ -n "$SSH_PUBLIC_KEY" ]; then
    mkdir -p /home/$DEPLOY_USER/.ssh
    echo "$SSH_PUBLIC_KEY" >> /home/$DEPLOY_USER/.ssh/authorized_keys
    chmod 700 /home/$DEPLOY_USER/.ssh
    chmod 600 /home/$DEPLOY_USER/.ssh/authorized_keys
    chown -R $DEPLOY_USER:$DEPLOY_USER /home/$DEPLOY_USER/.ssh
    echo_info "✅ SSH key added for deploy user"
else
    echo_warn "⚠️  Skipped SSH key setup. You'll need to add it manually later:"
    echo "   mkdir -p /home/$DEPLOY_USER/.ssh"
    echo "   nano /home/$DEPLOY_USER/.ssh/authorized_keys"
    echo "   chmod 700 /home/$DEPLOY_USER/.ssh"
    echo "   chmod 600 /home/$DEPLOY_USER/.ssh/authorized_keys"
    echo "   chown -R $DEPLOY_USER:$DEPLOY_USER /home/$DEPLOY_USER/.ssh"
fi

echo ""
echo "========================================="
echo_info "✅ VPS Setup Complete!"
echo "========================================="
echo ""
echo "Next steps:"
echo ""
echo "1. Edit the .env file with your secrets:"
echo "   sudo nano $APP_DIR/.env"
echo ""
echo "2. Test SSH connection as deploy user:"
echo "   ssh $DEPLOY_USER@\$(hostname -I | awk '{print \$1}')"
echo ""
echo "3. On your LOCAL machine, add this VPS as a git remote:"
echo "   git remote add production $DEPLOY_USER@\$(hostname -I | awk '{print \$1}'):$GIT_REPO_DIR"
echo ""
echo "4. Deploy your app:"
echo "   git push production main"
echo ""
echo "5. (Optional) Set up Nginx reverse proxy with SSL:"
echo "   See deploy/nginx.conf for configuration"
echo ""
echo "Useful commands:"
echo "  - Check service status: sudo systemctl status $APP_NAME"
echo "  - View logs: sudo journalctl -u $APP_NAME -f"
echo "  - Restart service: sudo systemctl restart $APP_NAME"
echo "  - Test deployment manually: cd $APP_DIR && sudo -u $DEPLOY_USER ./torcava"
echo ""
echo "========================================="

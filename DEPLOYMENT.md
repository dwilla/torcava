# Torcava Deployment Guide

This guide explains how to deploy Torcava to your VPS using the git-push deployment method.

## Overview

This setup allows you to deploy by simply running:
```bash
git push production main
```

Your code is automatically built, migrated, and deployed on your VPS.

## Prerequisites

- ✅ Ubuntu 24.04 LTS VPS
- ✅ SSH access to VPS
- ✅ Domain name (optional, but recommended for SSL)
- ✅ Stripe API keys

**VPS Details:**
- IP: `178.128.178.166`
- User: Will create `deploy` user during setup

## Step 1: VPS Initial Setup

### 1.1 Copy setup script to VPS

On your local machine:
```bash
# Copy the setup script to your VPS
scp deploy/vps-setup.sh root@178.128.178.166:/root/
```

### 1.2 Run the setup script

SSH into your VPS and run:
```bash
ssh root@178.128.178.166

# Run the setup script
chmod +x vps-setup.sh
./vps-setup.sh
```

This script will:
- ✅ Update system packages
- ✅ Install Go 1.24.2
- ✅ Install golang-migrate
- ✅ Create `deploy` user
- ✅ Set up git repository at `/var/repos/torcava.git`
- ✅ Create app directory at `/var/www/torcava`
- ✅ Install post-receive hook for auto-deployment
- ✅ Create systemd service
- ✅ Configure firewall (ports 22, 80, 443, 8080)

**Expected output:**
```
=========================================
✅ VPS Setup Complete!
=========================================
```

### 1.3 Configure environment variables

Edit the `.env` file on the VPS:
```bash
sudo nano /var/www/torcava/.env
```

Update with your actual values:
```bash
STRIPE_SECRET_KEY=sk_live_your_actual_key_here
DB_PATH=/var/www/torcava/torcava.db
USE_SSL=false
PORT=8080
```

## Step 2: Local Machine Setup

### 2.1 Add VPS as git remote

On your local machine, in your torcava project directory:
```bash
git remote add production deploy@178.128.178.166:/var/repos/torcava.git
```

### 2.2 Verify remote was added

```bash
git remote -v
```

You should see:
```
origin      https://github.com/dwilla/torcava.git (fetch)
origin      https://github.com/dwilla/torcava.git (push)
production  deploy@178.128.178.166:/var/repos/torcava.git (fetch)
production  deploy@178.128.178.166:/var/repos/torcava.git (push)
```

## Step 3: Deploy!

### 3.1 Push to production

```bash
git push production main
```

**What happens:**
1. 📦 Code is pushed to VPS
2. 🎨 Templ templates are generated
3. 🔨 Go binary is built
4. 🗄️ Database migrations run
5. 🔄 Service restarts
6. ✅ Deployment complete!

**Expected output:**
```
remote: =========================================
remote: Deploying Torcava...
remote: =========================================
remote: 📦 Checking out code to /var/www/torcava...
remote: 🎨 Generating templ templates...
remote: 🔨 Building application...
remote: ✅ Build successful!
remote: 🗄️ Running database migrations...
remote: 🔄 Restarting service...
remote: ✅ Service restarted successfully!
remote: =========================================
remote: 🚀 Deployment complete!
remote: =========================================
```

### 3.2 Access your app

Your app is now running at:
```
http://178.128.178.166:8080
```

## Step 4: Set Up SSL with Nginx (Recommended)

### 4.1 Point your domain to VPS

Create an A record pointing to `178.128.178.166`:
```
A    @              178.128.178.166
A    www            178.128.178.166
```

### 4.2 Configure Nginx

SSH into VPS:
```bash
ssh root@178.128.178.166

# Edit the nginx config
sudo nano /etc/nginx/sites-available/torcava
```

Copy the contents from `deploy/nginx.conf` and update:
- Replace `your-domain.com` with your actual domain

### 4.3 Enable site and get SSL certificate

```bash
# Create symlink
sudo ln -s /etc/nginx/sites-available/torcava /etc/nginx/sites-enabled/

# Test configuration
sudo nginx -t

# Restart Nginx
sudo systemctl restart nginx

# Get SSL certificate
sudo certbot --nginx -d your-domain.com -d www.your-domain.com
```

Your app is now available at:
```
https://your-domain.com
```

## Useful Commands

### On VPS:

```bash
# View app logs
sudo journalctl -u torcava -f

# Check service status
sudo systemctl status torcava

# Restart service manually
sudo systemctl restart torcava

# View recent logs
sudo journalctl -u torcava -n 50

# Check if app is listening
sudo netstat -tlnp | grep 8080
```

### On Local Machine:

```bash
# Deploy to production
git push production main

# Deploy specific branch
git push production feature-branch:main

# View git remotes
git remote -v
```

## Troubleshooting

### Deployment fails

```bash
# SSH into VPS and check logs
ssh deploy@178.128.178.166
sudo journalctl -u torcava -n 100
```

### Service won't start

```bash
# Check service status
sudo systemctl status torcava

# Check if port is in use
sudo netstat -tlnp | grep 8080

# Manually test the binary
cd /var/www/torcava
./torcava
```

### Database issues

```bash
# Check database permissions
ls -la /var/www/torcava/torcava.db

# Should be owned by deploy:deploy
sudo chown deploy:deploy /var/www/torcava/torcava.db

# Run migrations manually
cd /var/www/torcava
migrate -path database/migrations -database "sqlite3://torcava.db" up
```

### Build fails on deploy

```bash
# SSH into VPS
ssh deploy@178.128.178.166

# Try building manually
cd /var/www/torcava
/usr/local/go/bin/go build -o torcava .
```

### Can't connect to VPS

```bash
# Test SSH connection
ssh deploy@178.128.178.166

# If that fails, try as root
ssh root@178.128.178.166

# Check if deploy user exists
ssh root@178.128.178.166 "id deploy"
```

## Rolling Back

If you need to rollback to a previous version:

```bash
# On local machine, push previous commit
git push production previous-commit-hash:main --force

# Or revert and push
git revert HEAD
git push production main
```

## Database Backups

Create regular backups of your database:

```bash
# On VPS, create backup script
cat > /home/deploy/backup-db.sh << 'EOF'
#!/bin/bash
BACKUP_DIR="/home/deploy/backups"
mkdir -p $BACKUP_DIR
cp /var/www/torcava/torcava.db "$BACKUP_DIR/torcava-$(date +%Y%m%d-%H%M%S).db"
# Keep only last 7 days
find $BACKUP_DIR -name "torcava-*.db" -mtime +7 -delete
EOF

chmod +x /home/deploy/backup-db.sh

# Add to crontab (daily at 2am)
(crontab -l 2>/dev/null; echo "0 2 * * * /home/deploy/backup-db.sh") | crontab -
```

## Monitoring

### Check resource usage

```bash
# CPU and memory
htop

# Disk space
df -h

# App resource usage
ps aux | grep torcava
```

### View Nginx logs

```bash
# Access logs
sudo tail -f /var/log/nginx/torcava-access.log

# Error logs
sudo tail -f /var/log/nginx/torcava-error.log
```

## Security Recommendations

1. **Disable password authentication:**
   ```bash
   sudo nano /etc/ssh/sshd_config
   # Set: PasswordAuthentication no
   sudo systemctl restart sshd
   ```

2. **Keep system updated:**
   ```bash
   sudo apt update && sudo apt upgrade -y
   ```

3. **Monitor failed login attempts:**
   ```bash
   sudo journalctl -u ssh -n 100
   ```

4. **Use strong Stripe keys** and never commit them to git

5. **Regular backups** of database and .env file

## Cost Estimate

- **VPS**: $6-12/month (DigitalOcean Basic Droplet)
- **Domain**: $10-15/year
- **SSL Certificate**: Free (Let's Encrypt)
- **Total**: ~$6-12/month + domain

## Support

For issues:
1. Check logs: `sudo journalctl -u torcava -f`
2. Review this guide's troubleshooting section
3. Check VPS firewall settings: `sudo ufw status`
4. Verify environment variables: `sudo cat /var/www/torcava/.env`

---

**That's it!** You now have a production-ready deployment setup with git-push deploys. 🚀

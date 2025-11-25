# SSL/HTTPS Setup Guide

This guide walks you through adding SSL/HTTPS to your Torcava deployment using Let's Encrypt (free SSL certificates) and nginx.

## Prerequisites

- ✅ Domain name pointing to your VPS IP (23.147.228.10)
- ✅ App already deployed and running on VPS
- ✅ Ports 80 and 443 open in firewall

## Quick Overview

**What we're doing:**
1. Install nginx and certbot
2. Configure nginx as reverse proxy
3. Get free SSL certificate from Let's Encrypt
4. Automatically renew certificates

**Time required:** ~10 minutes

---

## Step 1: Point Your Domain to VPS

In your domain registrar's DNS settings, create these A records:

```
Type    Name    Value               TTL
A       @       23.147.228.10       3600
A       www     23.147.228.10       3600
```

**Wait for DNS propagation** (5-30 minutes). Test with:
```bash
# On your local machine
dig your-domain.com +short
# Should return: 23.147.228.10
```

---

## Step 2: Install Nginx and Certbot

SSH into your VPS:
```bash
ssh root@23.147.228.10
```

Install required packages:
```bash
# Update package list
sudo apt update

# Install nginx
sudo apt install -y nginx

# Install certbot for Let's Encrypt
sudo apt install -y certbot python3-certbot-nginx

# Start nginx
sudo systemctl start nginx
sudo systemctl enable nginx

# Verify nginx is running
sudo systemctl status nginx
```

---

## Step 3: Configure Nginx (Initial HTTP Config)

Create nginx config for your app:
```bash
# Copy the template from your deployed app
sudo cp /var/www/torcava/deploy/nginx.conf /etc/nginx/sites-available/torcava

# Edit the config
sudo nano /etc/nginx/sites-available/torcava
```

**IMPORTANT:** Replace `your-domain.com` with your actual domain in these lines:
- Line 9: `server_name your-domain.com www.your-domain.com;`
- Line 26: `server_name your-domain.com www.your-domain.com;`
- Line 29-31: All SSL certificate paths

**For now**, comment out the HTTPS server block (lines 23-87). We'll enable it after getting the certificate.

Your initial config should look like this:
```nginx
# Nginx configuration for Torcava

# HTTP server (for Let's Encrypt challenge)
server {
    listen 80;
    listen [::]:80;
    server_name your-domain.com www.your-domain.com;  # ← CHANGE THIS

    # Let's Encrypt challenge
    location /.well-known/acme-challenge/ {
        root /var/www/html;
    }

    # Proxy to Go application (temporary, until we get SSL)
    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}

# HTTPS server - COMMENTED OUT UNTIL WE GET CERTIFICATE
# We'll uncomment this after step 4
# server {
#     listen 443 ssl http2;
#     ...
# }
```

Save and exit (Ctrl+X, Y, Enter).

---

## Step 4: Enable the Site

```bash
# Create symlink to enable the site
sudo ln -s /etc/nginx/sites-available/torcava /etc/nginx/sites-enabled/

# Remove default nginx site (optional)
sudo rm /etc/nginx/sites-enabled/default

# Test nginx configuration
sudo nginx -t

# If test passes, reload nginx
sudo systemctl reload nginx
```

Test that nginx is proxying to your app:
```bash
curl http://your-domain.com
# Should return your app's homepage
```

---

## Step 5: Get SSL Certificate with Let's Encrypt

Now get your free SSL certificate:

```bash
# Get certificate for your domain
sudo certbot --nginx -d your-domain.com -d www.your-domain.com
```

**Follow the prompts:**
1. Enter your email (for renewal notifications)
2. Agree to Terms of Service (Y)
3. Share email with EFF? (your choice, N is fine)
4. Choose option 2: "Redirect HTTP to HTTPS" (recommended)

**Expected output:**
```
Successfully received certificate.
Certificate is saved at: /etc/letsencrypt/live/your-domain.com/fullchain.pem
Key is saved at:         /etc/letsencrypt/live/your-domain.com/privkey.pem
```

Certbot automatically:
- ✅ Gets SSL certificate
- ✅ Updates nginx config to use HTTPS
- ✅ Sets up HTTP → HTTPS redirect
- ✅ Configures auto-renewal

---

## Step 6: Update Nginx Config with Security Headers

Certbot updated your config, but let's add security headers:

```bash
sudo nano /etc/nginx/sites-available/torcava
```

Find the `server` block for port 443 and make sure it has these settings:

```nginx
server {
    listen 443 ssl http2;
    listen [::]:443 ssl http2;
    server_name your-domain.com www.your-domain.com;

    # SSL certificates (managed by Certbot)
    ssl_certificate /etc/letsencrypt/live/your-domain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/your-domain.com/privkey.pem;
    
    # SSL configuration
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;
    ssl_prefer_server_ciphers on;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;

    # Security headers
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Referrer-Policy "no-referrer-when-downgrade" always;
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;

    # Logging
    access_log /var/log/nginx/torcava-access.log;
    error_log /var/log/nginx/torcava-error.log;

    # Proxy to Go application
    location / {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        
        # Proxy headers
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Forwarded-Host $host;
        proxy_set_header X-Forwarded-Port $server_port;
    }
}
```

Test and reload:
```bash
sudo nginx -t
sudo systemctl reload nginx
```

---

## Step 7: Test HTTPS

Test your SSL setup:

```bash
# Should redirect to HTTPS
curl -I http://your-domain.com

# Should return 200 OK with HTTPS
curl -I https://your-domain.com

# Test SSL certificate
curl https://your-domain.com
```

Visit in your browser:
```
https://your-domain.com
```

You should see:
- 🔒 Padlock icon in address bar
- HTTPS in the URL
- Your app working normally

---

## Step 8: Verify Auto-Renewal

Let's Encrypt certificates expire after 90 days. Certbot sets up automatic renewal.

Test the renewal process:
```bash
# Dry run (doesn't actually renew)
sudo certbot renew --dry-run
```

If successful, you'll see:
```
Congratulations, all simulated renewals succeeded
```

The auto-renewal timer runs twice daily:
```bash
# Check renewal timer status
sudo systemctl status certbot.timer

# View renewal logs
sudo journalctl -u certbot.service
```

---

## Step 9: Update Stripe Webhooks (Important!)

If you're using Stripe webhooks, update them to use HTTPS:

1. Go to Stripe Dashboard → Developers → Webhooks
2. Edit your webhook endpoint
3. Change URL from `http://your-domain.com/webhook` to `https://your-domain.com/webhook`
4. Update your webhook signing secret in `/var/www/torcava/.env` if it changed

---

## Step 10: Update App Configuration (Optional)

If your Go app needs to know it's behind HTTPS:

```bash
sudo nano /var/www/torcava/.env
```

Update:
```bash
USE_SSL=true
```

Restart the app:
```bash
sudo systemctl restart torcava
```

---

## Testing Your SSL Setup

### Check SSL Grade
Visit: https://www.ssllabs.com/ssltest/analyze.html?d=your-domain.com

Goal: A or A+ rating

### Test HTTPS Redirect
```bash
curl -I http://your-domain.com
# Should see: Location: https://your-domain.com
```

### Test Security Headers
```bash
curl -I https://your-domain.com
# Should see security headers in response
```

### Test in Browsers
- Chrome: Should show padlock, "Connection is secure"
- Firefox: Should show padlock
- Safari: Should show padlock

---

## Firewall Configuration

Make sure ports are open:
```bash
sudo ufw status
```

Should show:
```
80/tcp                     ALLOW       Anywhere
443/tcp                    ALLOW       Anywhere
22/tcp                     ALLOW       Anywhere
```

If not, add them:
```bash
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
```

You can now optionally close port 8080 to external access (nginx will still access it locally):
```bash
# Block external access to 8080
sudo ufw deny 8080/tcp
```

---

## Monitoring

### View Nginx Logs
```bash
# Access logs
sudo tail -f /var/log/nginx/torcava-access.log

# Error logs
sudo tail -f /var/log/nginx/torcava-error.log

# View recent errors
sudo grep error /var/log/nginx/torcava-error.log
```

### View SSL Certificate Info
```bash
# Certificate expiry date
sudo certbot certificates

# Detailed certificate info
openssl x509 -in /etc/letsencrypt/live/your-domain.com/fullchain.pem -text -noout
```

---

## Troubleshooting

### Issue: "Connection refused" when visiting domain

**Check nginx is running:**
```bash
sudo systemctl status nginx
```

**Check if nginx is listening:**
```bash
sudo netstat -tlnp | grep nginx
# Should show :80 and :443
```

**Check app is running:**
```bash
sudo systemctl status torcava
sudo netstat -tlnp | grep 8080
```

---

### Issue: "Certificate not found" error

**Check if certificate exists:**
```bash
sudo ls -la /etc/letsencrypt/live/your-domain.com/
```

**If missing, run certbot again:**
```bash
sudo certbot --nginx -d your-domain.com -d www.your-domain.com
```

---

### Issue: DNS not resolving

**Test DNS:**
```bash
dig your-domain.com +short
nslookup your-domain.com
```

**If not returning 23.147.228.10:**
- Check DNS settings in your domain registrar
- Wait 5-30 minutes for propagation
- Try from different network/device

---

### Issue: "too many certificates already issued"

Let's Encrypt has rate limits (5 certificates per domain per week).

**Check rate limits:**
https://crt.sh/?q=your-domain.com

**Wait 7 days** or use staging environment for testing:
```bash
sudo certbot --staging --nginx -d your-domain.com -d www.your-domain.com
```

---

### Issue: Nginx config test fails

```bash
sudo nginx -t
```

**Common errors:**
- Missing semicolon
- Wrong domain name
- Certificate path doesn't exist
- Duplicate server_name

**Reset to default and start over:**
```bash
sudo rm /etc/nginx/sites-enabled/torcava
sudo cp /var/www/torcava/deploy/nginx.conf /etc/nginx/sites-available/torcava
# Edit and try again
```

---

### Issue: 502 Bad Gateway

This means nginx can't reach your Go app.

**Check if app is running:**
```bash
sudo systemctl status torcava
```

**Check if app is listening on 8080:**
```bash
sudo netstat -tlnp | grep 8080
```

**Test app directly:**
```bash
curl http://localhost:8080
```

**If not working, check app logs:**
```bash
sudo journalctl -u torcava -n 50
```

---

## Certificate Renewal

Certificates auto-renew, but if you need to renew manually:

```bash
# Force renewal (only works within 30 days of expiry)
sudo certbot renew --force-renewal

# Test renewal process
sudo certbot renew --dry-run
```

After renewal, nginx automatically reloads.

---

## Rolling Back to HTTP Only

If you need to remove HTTPS:

```bash
# Stop nginx
sudo systemctl stop nginx

# Remove site config
sudo rm /etc/nginx/sites-enabled/torcava

# Revoke certificate (optional)
sudo certbot revoke --cert-path /etc/letsencrypt/live/your-domain.com/fullchain.pem

# Delete certificate files
sudo certbot delete --cert-name your-domain.com

# Restart nginx
sudo systemctl start nginx
```

Your app will still be accessible at `http://23.147.228.10:8080`

---

## Summary

**What you've set up:**
- ✅ Free SSL certificate from Let's Encrypt
- ✅ Nginx reverse proxy with HTTPS
- ✅ Automatic HTTP → HTTPS redirect
- ✅ Security headers for better protection
- ✅ Auto-renewal of certificates (every 60 days)
- ✅ A/A+ SSL rating

**Your app is now accessible at:**
- ✅ https://your-domain.com (secure)
- ✅ https://www.your-domain.com (secure)
- ✅ http://your-domain.com (redirects to HTTPS)

**Next steps:**
- Update Stripe webhooks to use HTTPS
- Test checkout flow with HTTPS
- Add domain to Stripe's allowed redirect URLs
- Monitor nginx logs for any issues

---

## Quick Reference Commands

```bash
# Check SSL certificate expiry
sudo certbot certificates

# Renew certificates manually
sudo certbot renew

# Test nginx config
sudo nginx -t

# Reload nginx
sudo systemctl reload nginx

# View nginx logs
sudo tail -f /var/log/nginx/torcava-error.log

# Check if ports are open
sudo ufw status

# Test SSL with curl
curl -I https://your-domain.com
```

---

**That's it!** Your app now has enterprise-grade SSL/HTTPS. 🔒

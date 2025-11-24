# Quick Start Guide - Torcava Deployment

Get your app deployed in 5 steps!

## Prerequisites

- Ubuntu 24.04 LTS VPS
- Root SSH access to VPS
- Your VPS IP address

## Step 1: Get Your SSH Public Key

On your **local machine**:
```bash
cat ~/.ssh/id_ed25519.pub
```

Copy the entire output. If you don't have a key, create one:
```bash
ssh-keygen -t ed25519 -C "your-email@example.com"
```

## Step 2: Copy Setup Script to VPS

Replace `YOUR_VPS_IP` with your actual IP:
```bash
scp deploy/vps-setup.sh root@YOUR_VPS_IP:/root/
```

## Step 3: Run Setup Script

```bash
# SSH to VPS
ssh root@YOUR_VPS_IP

# Run setup
chmod +x vps-setup.sh
./vps-setup.sh
```

When prompted, **paste your SSH public key** from Step 1.

## Step 4: Configure Environment Variables

Still on the VPS:
```bash
sudo nano /var/www/torcava/.env
```

Update your Stripe keys:
```
STRIPE_SECRET_KEY=sk_live_your_actual_key_here
```

Save (Ctrl+X, Y, Enter) and exit:
```bash
exit
```

## Step 5: Deploy!

Back on your **local machine**:
```bash
# Add git remote (replace YOUR_VPS_IP)
git remote add production deploy@YOUR_VPS_IP:/var/repos/torcava.git

# Deploy!
git push production main
```

## Done! 🚀

Your app is now running at:
```
http://YOUR_VPS_IP:8080
```

## Common Issues

### "Permission denied (publickey)" on git push

Your SSH key wasn't added properly. Run on VPS:
```bash
ssh root@YOUR_VPS_IP
mkdir -p /home/deploy/.ssh
nano /home/deploy/.ssh/authorized_keys
# Paste your public key, save
chmod 700 /home/deploy/.ssh
chmod 600 /home/deploy/.ssh/authorized_keys
chown -R deploy:deploy /home/deploy/.ssh
```

### Service won't start

Check logs:
```bash
ssh root@YOUR_VPS_IP
journalctl -u torcava -n 50
```

### Need to redeploy

Just push again:
```bash
git push production main
```

## Next Steps

- Set up a domain name
- Configure SSL with certbot
- Set up database backups

See `DEPLOYMENT.md` for detailed instructions.

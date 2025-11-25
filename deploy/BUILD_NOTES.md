# Build System Notes

## Cross-Platform Compilation

### How It Works

This project uses a **server-side build** approach:

1. **Local Development (Mac)**: You write code and test locally
2. **Git Push**: You push **source code only** to the VPS
3. **VPS Builds**: The Linux server compiles the binary on Linux for Linux
4. **Service Runs**: The systemd service runs the Linux binary

### What Gets Pushed to VPS

✅ **Source Code**:
- `*.go` files
- `*.templ` template files  
- `go.mod` and `go.sum`
- Database migrations
- Configuration files

❌ **Generated/Binary Files** (in `.gitignore`):
- `torcava` - compiled binary
- `*_templ.go` - generated template files
- `*.db` - database files
- `.env` - secrets

### Build Process on VPS

When you run `git push production main`, the post-receive hook:

```bash
1. Checks out source code to /var/www/torcava
2. Runs: templ generate (creates *_templ.go files)
3. Runs: go build -o torcava . (compiles for Linux)
4. Runs: migrate (database migrations)
5. Restarts: systemctl restart torcava
```

### Why Not Cross-Compile Locally?

We **could** cross-compile on Mac:
```bash
GOOS=linux GOARCH=amd64 go build -o torcava .
```

But we don't because:
- ❌ Requires templ files generated first
- ❌ Have to manage multiple build scripts
- ❌ Increases git repo size with binaries
- ❌ More complex workflow
- ✅ Server-side build is simpler and cleaner

### Local Development

To run locally on Mac:

```bash
# Generate templ files
templ generate

# Build for Mac
go build -o torcava .

# Run locally
./torcava
```

The Mac binary (`torcava`) is ignored by git and never pushed.

### Verifying Build Target

To verify the binary was built for Linux:

```bash
# On VPS
ssh deploy@YOUR_VPS_IP
file /var/www/torcava/torcava
# Output: ELF 64-bit LSB executable, x86-64, Linux

# Compare to Mac build
file ./torcava  # On Mac
# Output: Mach-O 64-bit executable arm64
```

### Common Issues

**Binary won't run on VPS**:
- Make sure `torcava` binary is in `.gitignore`
- Verify it's not tracked: `git ls-files | grep torcava`
- If tracked, remove: `git rm --cached torcava`

**Templ generation fails**:
- Ensure templ is installed for deploy user
- Check: `ssh deploy@YOUR_VPS_IP "which templ"`
- Should be: `/home/deploy/go/bin/templ`

**Build fails on VPS**:
- Check Go version: `ssh deploy@YOUR_VPS_IP "go version"`
- View logs: `ssh root@YOUR_VPS_IP "journalctl -u torcava -n 50"`
- Test manually: `ssh deploy@YOUR_VPS_IP "cd /var/www/torcava && go build ."`

## Architecture Summary

```
┌─────────────────┐
│  Mac (Darwin)   │
│                 │
│  *.go files     │
│  *.templ files  │
└────────┬────────┘
         │ git push
         │ (source only)
         ▼
┌─────────────────┐
│ VPS (Linux)     │
│                 │
│ 1. templ gen    │
│ 2. go build     │
│ 3. systemd run  │
└─────────────────┘
```

This ensures the right binary for the right platform every time! 🚀

# Amul Stock Notifier

A simple Go application that checks Amul product availability and sends notifications via cron.

## Files

- **`main.go`** - Core Go application for checking single product
- **`amul-notifier`** - Compiled binary
- **`amul-multi-checker.sh`** - Bash script to check multiple products
- **`setup-cron.sh`** - One-command setup script
- **`go.mod`** & **`go.sum`** - Go dependencies

## Quick Start

```bash
# Setup everything with cron
./setup-cron.sh

# Manual test
./amul-multi-checker.sh
```

## Add Products

Edit `amul-multi-checker.sh` and add to the PRODUCTS array:

```bash
declare -a PRODUCTS=(
    "amul-high-protein-plain-lassi-200-ml-or-pack-of-30:641032"
    "your-new-product:pincode"
)
```

## Monitor

- **Logs:** `tail -f /tmp/amul-stock.log`
- **Service Status:** `launchctl list | grep amul`
- **Manual Test:** `/usr/local/bin/amul-multi-checker.sh`

## Cron Management

- **View cron jobs:** `crontab -l`
- **Edit cron jobs:** `crontab -e`
- **Remove amul job:** `crontab -l | grep -v amul-multi-checker | crontab -`
- **Current schedule:** Every 3 minutes
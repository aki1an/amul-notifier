#!/bin/bash

echo "Amul Multi-Product Notifier Setup"

# uncomment the below line to clean build
# go build -o amul-notifier main.go

sudo cp amul-notifier /usr/local/bin/
sudo chmod +x /usr/local/bin/amul-notifier

sudo cp amul-multi-checker.sh /usr/local/bin/
sudo chmod +x /usr/local/bin/amul-multi-checker.sh

(crontab -l 2>/dev/null; echo "*/5 * * * * /usr/local/bin/amul-multi-checker.sh") | crontab -

echo "Setup complete"
echo "Logs: tail -f /tmp/amul-stock.log"
echo "Test: /usr/local/bin/amul-multi-checker.sh"
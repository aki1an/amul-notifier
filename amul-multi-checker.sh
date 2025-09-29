#!/bin/bash

# Amul Multi-Product Checker
# Cross-platform script to check multiple products

# Get the directory where this script is located
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Define the binary name and try to locate it
BINARY_NAME="amul-notifier"
BINARY_PATH=""

# Look for the binary in multiple locations
if [ -f "${SCRIPT_DIR}/${BINARY_NAME}" ]; then
    BINARY_PATH="${SCRIPT_DIR}/${BINARY_NAME}"
elif [ -f "${SCRIPT_DIR}/amul-notifier" ]; then
    BINARY_PATH="${SCRIPT_DIR}/amul-notifier"
elif command -v "${BINARY_NAME}" &> /dev/null; then
    BINARY_PATH="${BINARY_NAME}"
else
    echo "Error: ${BINARY_NAME} binary not found!"
    echo "Please build the binary first with: go build -o ${BINARY_NAME}"
    exit 1
fi

echo "Using binary: ${BINARY_PATH}"

# Define products and their pincodes
declare -a PRODUCTS=(
    "amul-chocolate-whey-protein-34-g-or-pack-of-60-sachets:603202"
    "amul-high-protein-plain-lassi-200-ml-or-pack-of-30:603202"
)

echo "[$(date '+%Y-%m-%d %H:%M:%S')] Starting Amul stock check for ${#PRODUCTS[@]} products..."

# Loop through each product
for item in "${PRODUCTS[@]}"; do
    # Split product and pincode
    IFS=':' read -r product pincode <<< "$item"
    
    echo "Checking: $product at $pincode"
    
    # Run the Go program for this product with error handling
    if ! "${BINARY_PATH}" "$product" "$pincode"; then
        echo "Warning: Failed to check $product at $pincode"
    fi
    
    # Small delay between checks to be nice to the server
    sleep 5
done

echo "[$(date '+%Y-%m-%d %H:%M:%S')] Completed checking all products."
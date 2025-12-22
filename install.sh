#!/bin/bash
set -e

# Detect OS and arch
OS=$(uname -s)
ARCH=$(uname -m)

# Map architecture to GoReleaser format
case $ARCH in
    x86_64) ARCH="x86_64" ;;
    aarch64|arm64) ARCH="arm64" ;;
    *) echo "❌ Unsupported architecture: $ARCH"; exit 1 ;;
esac

# Determine archive extension based on OS
case $OS in
    Linux|Darwin)
        EXT="tar.gz"
        ;;
    MINGW*|MSYS*|CYGWIN*)
        OS="Windows"
        EXT="zip"
        ;;
    *)
        echo "❌ Unsupported OS: $OS"
        exit 1
        ;;
esac

# Construct download URL
REPO="aze3ma/canon"
ARCHIVE="canon_${OS}_${ARCH}.${EXT}"
URL="https://github.com/${REPO}/releases/latest/download/${ARCHIVE}"

echo "📦 Downloading Canon for ${OS}/${ARCH}..."
if ! curl -fsSL "$URL" -o "$ARCHIVE"; then
    echo "❌ Failed to download from $URL"
    exit 1
fi

# Extract binary from archive
echo "📂 Extracting binary..."
case $EXT in
    tar.gz)
        tar xzf "$ARCHIVE"
        ;;
    zip)
        unzip -q "$ARCHIVE"
        ;;
esac

# Clean up archive
rm "$ARCHIVE"

# Make binary executable
chmod +x canon

# Install location
echo "📌 Installing Canon..."
if [ -w /usr/local/bin ] 2>/dev/null; then
    sudo mv canon /usr/local/bin/
    echo "✅ Installed to /usr/local/bin/canon"
else
    mkdir -p ~/.local/bin
    mv canon ~/.local/bin/
    echo "✅ Installed to ~/.local/bin/canon"
    echo "⚠️  Add ~/.local/bin to your PATH if not already done"
fi

# Verify installation
echo ""
if command -v canon >/dev/null 2>&1; then
    canon version
    echo ""
    echo "✅ Canon installed successfully!"
else
    echo "⚠️  Canon installed but not found in PATH"
    echo "   Try running: export PATH=\"\$HOME/.local/bin:\$PATH\""
fi

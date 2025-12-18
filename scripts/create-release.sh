#!/bin/bash

# Helper script to create a GitHub release
# Usage: ./scripts/create-release.sh v1.0.0

set -e

VERSION=$1

if [ -z "$VERSION" ]; then
    echo "Error: Version required"
    echo "Usage: $0 v1.0.0"
    exit 1
fi

# Validate version format
if [[ ! $VERSION =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    echo "Error: Version must be in format v1.0.0"
    exit 1
fi

# Check if gh CLI is installed
if ! command -v gh &> /dev/null; then
    echo "Error: GitHub CLI (gh) is required"
    echo "Install it from: https://cli.github.com/"
    exit 1
fi

# Check if authenticated
if ! gh auth status &> /dev/null; then
    echo "Error: Not authenticated with GitHub CLI"
    echo "Run: gh auth login"
    exit 1
fi

# Build binaries
echo "Building binaries..."
make build-all

# Create release notes
RELEASE_NOTES=$(cat <<EOF
## Release $VERSION

### Installation

**Linux/macOS:**
\`\`\`bash
curl -fsSL https://raw.githubusercontent.com/\$(gh repo view --json owner -q .owner.login)/dock-log/main/install.sh | bash
\`\`\`

**Windows:**
\`\`\`powershell
irm https://raw.githubusercontent.com/\$(gh repo view --json owner -q .owner.login)/dock-log/main/install.ps1 | iex
\`\`\`

### Downloads

See [INSTALL.md](INSTALL.md) for detailed installation instructions.
EOF
)

# Create release
echo "Creating release $VERSION..."
gh release create "$VERSION" \
    --title "Release $VERSION" \
    --notes "$RELEASE_NOTES" \
    bin/dock-log-* \
    --draft=false

echo "Release created successfully!"
echo "View it at: $(gh repo view --json url -q .url)/releases/tag/$VERSION"


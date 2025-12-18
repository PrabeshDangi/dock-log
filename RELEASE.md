# Release Guide

This guide explains how to create and publish releases for dock-log.

## Automated Release (GitHub Actions)

The repository includes a GitHub Actions workflow that automatically builds and publishes releases when you push a tag.

### Creating a Release via Tag

1. **Update version numbers** (if needed) in:

   - `build.sh`
   - `build.ps1`
   - `Makefile`

2. **Commit your changes:**

   ```bash
   git add .
   git commit -m "Prepare release v1.0.0"
   ```

3. **Create and push a tag:**

   ```bash
   git tag -a v1.0.0 -m "Release v1.0.0"
   git push origin v1.0.0
   ```

4. **GitHub Actions will automatically:**
   - Build binaries for all platforms (Linux, macOS, Windows)
   - Create a GitHub release with all binaries
   - Generate checksums for verification

### Creating a Release via GitHub UI

1. Go to **Actions** tab in GitHub
2. Select **Release** workflow
3. Click **Run workflow**
4. Enter version tag (e.g., `v1.0.0`)
5. Click **Run workflow**

## Manual Release

If you prefer to create releases manually:

1. **Update install scripts** - Replace `PrabeshDangi` with your GitHub username in:

   - `install.sh`
   - `install.ps1`

2. **Build binaries for all platforms:**

   ```bash
   make build-all
   ```

3. **Create checksums:**

   ```bash
   cd bin
   sha256sum dock-log-* > checksums.txt
   ```

4. **Create release on GitHub:**

   - Go to Releases → Draft a new release
   - Tag version: `v1.0.0`
   - Release title: `Release v1.0.0`
   - Upload all binaries from `bin/` directory
   - Upload `checksums.txt`
   - Add release notes (see example below)

5. **Publish the release**

## Release Notes Template

````markdown
## Release v1.0.0

### Installation

**Linux/macOS:**

```bash
curl -fsSL https://raw.githubusercontent.com/PrabeshDangi/dock-log/main/install.sh | bash
```
````

**Windows:**

```powershell
irm https://raw.githubusercontent.com/PrabeshDangi/dock-log/main/install.ps1 | iex
```

### Downloads

See [INSTALL.md](INSTALL.md) for detailed installation instructions.

### Changes

- List major changes here
- Bug fixes
- New features

````

## Version Numbering

Follow [Semantic Versioning](https://semver.org/):
- **MAJOR**: Breaking changes
- **MINOR**: New features (backward compatible)
- **PATCH**: Bug fixes (backward compatible)

Examples:
- `v1.0.0` - Initial release
- `v1.1.0` - New features
- `v1.0.1` - Bug fixes
- `v2.0.0` - Breaking changes

## Pre-release Checklist

Before creating a release:

- [ ] All tests pass (`make test`)
- [ ] Code is formatted (`gofmt`)
- [ ] Documentation is updated
- [ ] Install scripts have correct repository name
- [ ] Version numbers are consistent
- [ ] CHANGELOG is updated (if maintained)
- [ ] Binaries are tested on target platforms

## Testing Releases

After creating a release, test the installation:

**Linux/macOS:**
```bash
# Test installation script
curl -fsSL https://raw.githubusercontent.com/PrabeshDangi/dock-log/main/install.sh | bash

# Verify installation
dock-log --version
````

**Windows:**

```powershell
# Test installation script
irm https://raw.githubusercontent.com/PrabeshDangi/dock-log/main/install.ps1 | iex

# Verify installation
dock-log.exe --version
```

## Troubleshooting

### Build Fails

- Check Go version (requires 1.24+)
- Verify all dependencies: `go mod download`
- Check for syntax errors: `go build ./...`

### Release Not Appearing

- Check GitHub Actions workflow status
- Verify tag was pushed: `git ls-remote --tags origin`
- Check GitHub repository settings for workflow permissions

### Binaries Missing from Release

- Verify artifacts were uploaded in GitHub Actions
- Check file size limits (GitHub has limits)
- Ensure all build jobs completed successfully

# GitHub Release Setup Guide

Before releasing your project to GitHub, follow these steps:

## 1. Update Repository References

Replace `PrabeshDangi` with your actual GitHub username in the following files:

### Installation Scripts

1. **install.sh** (line 17):

   ```bash
   REPO="PrabeshDangi/dock-log"  # Change to your username
   ```

2. **install.ps1** (line 9):
   ```powershell
   $REPO = "PrabeshDangi/dock-log"  # Change to your username
   ```

### Documentation

3. **README.md**: Search for `PrabeshDangi` and replace all occurrences

4. **INSTALL.md**: Search for `PrabeshDangi` and replace all occurrences

5. **RELEASE.md**: Search for `PrabeshDangi` and replace all occurrences

## 2. Verify GitHub Actions Workflow

The workflow file `.github/workflows/release.yml` should work automatically. No changes needed unless:

- You want to change the Go version
- You want to add/remove build platforms

## 3. Initial Release Steps

1. **Push your code to GitHub:**

   ```bash
   git remote add origin https://github.com/PrabeshDangi/dock-log.git
   git branch -M main
   git push -u origin main
   ```

2. **Create your first release:**

   ```bash
   git tag -a v1.0.0 -m "Initial release"
   git push origin v1.0.0
   ```

3. **Wait for GitHub Actions** to build and publish the release (check Actions tab)

4. **Test the installation:**

   ```bash
   # Linux/macOS
   curl -fsSL https://raw.githubusercontent.com/PrabeshDangi/dock-log/main/install.sh | bash

   # Windows
   irm https://raw.githubusercontent.com/PrabeshDangi/dock-log/main/install.ps1 | iex
   ```

## 4. Optional: GitHub CLI Release

If you have GitHub CLI installed, you can use the helper script:

```bash
# Make sure you're authenticated
gh auth login

# Create a release
./scripts/create-release.sh v1.0.0
```

## 5. Update Badges (Optional)

If you want to add badges to your README, update these in README.md:

```markdown
![GitHub release](https://img.shields.io/github/v/release/PrabeshDangi/dock-log)
![GitHub downloads](https://img.shields.io/github/downloads/PrabeshDangi/dock-log/total)
![GitHub stars](https://img.shields.io/github/stars/PrabeshDangi/dock-log)
```

## 6. Enable GitHub Pages (Optional)

If you want to host documentation:

1. Go to Settings → Pages
2. Select source: `main` branch, `/docs` folder (or root)
3. Your documentation will be available at: `https://PrabeshDangi.github.io/dock-log`

## Checklist

Before your first release:

- [ ] Updated all `PrabeshDangi` references
- [ ] Tested build locally (`make build-all`)
- [ ] Verified GitHub Actions workflow file exists
- [ ] Pushed code to GitHub
- [ ] Created first tag and release
- [ ] Tested installation scripts
- [ ] Verified binaries work on target platforms
- [ ] Updated LICENSE file (if needed)

## Troubleshooting

### GitHub Actions Not Running

- Check repository Settings → Actions → General
- Ensure "Allow all actions and reusable workflows" is enabled
- Verify workflow file is in `.github/workflows/` directory

### Release Not Created

- Check Actions tab for workflow failures
- Verify tag was pushed: `git ls-remote --tags origin`
- Check for error messages in workflow logs

### Installation Script Fails

- Verify repository name is correct in scripts
- Check if release exists and binaries are available
- Verify download URLs are accessible

## Next Steps

After your first release:

1. Share your project!
2. Monitor issues and pull requests
3. Plan future releases using [RELEASE.md](RELEASE.md)
4. Update CHANGELOG (if maintained)

Good luck with your release! 🚀

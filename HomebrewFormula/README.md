# Homebrew Formula for art-dupl

This directory contains the Homebrew formula for installing art-dupl.

## Installation

No Homebrew route works today (2026-12-25). No tap publishes the formula: the release
pipeline skips its Homebrew upload, and `LarsArtmann/homebrew-tap` holds no `art-dupl`
formula. The file in this directory is a template, with a placeholder version and
placeholder checksums. Fill it as described under "Updating the Formula", then
`brew install --build-from-source ./art-dupl.rb` (untested here: this machine has no
Homebrew). Until a tap publishes the formula, the documented route is
`go install github.com/LarsArtmann/art-dupl/cmd/art-dupl@latest`.

## Updating the Formula

When a new release is created (archive names are `art-dupl_<version>_<OsTitle>_<arch>.tar.gz` with `x86_64` or
`arm64` from the first release after v0.11.0; the releases up to v0.11.0 carry a dot after the first underscore,
for example `art-dupl_.0.11.0_Linux_x86_64.tar.gz`):

1. Download the release archives for each platform
2. Calculate SHA256 checksums:
   ```bash
   sha256sum art-dupl_1.0.0_Darwin_arm64.tar.gz
   sha256sum art-dupl_1.0.0_Darwin_x86_64.tar.gz
   sha256sum art-dupl_1.0.0_Linux_arm64.tar.gz
   sha256sum art-dupl_1.0.0_Linux_x86_64.tar.gz
   ```
3. Update the formula with new version and checksums
4. Test locally:
   ```bash
   brew audit --strict --online art-dupl
   brew install --build-from-source ./art-dupl.rb
   brew test art-dupl
   ```

## Shell Completions

The formula automatically installs shell completions for:

- Bash
- Zsh
- Fish

## Verification

After installation, verify with:

```bash
art-dupl --version
art-dupl stats --help
```

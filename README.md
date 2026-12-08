# awssso

A CLI for AWS SSO — discover your accounts and roles, configure `~/.aws/config`, and authenticate with an interactive profile picker.

## Installation

### Homebrew (macOS and Linux)

```bash
brew install kry-oss/tap/awssso
```

No GitHub token is needed. Upgrade with `brew upgrade awssso`.

Shell integration is added to your `.zshrc`, `.bashrc`, or `config.fish` automatically during installation. **Open a new terminal window** (or `source` your rc file) for it to take effect.

If the automatic setup didn't work (e.g. wrong shell detected), run:

```bash
awssso setup-shell             # auto-detect
awssso setup-shell --shell zsh # force a specific shell
```

Or add the integration manually:

```bash
# zsh / bash
eval "$(awssso init)"

# fish
awssso init | source
```

### Release tarball

Download the archive for your platform from the
[releases page](https://github.com/kry-oss/awssso/releases), verify it against
`checksums.txt`, put `awssso` on your `PATH`, and run `awssso setup-shell` once.

### From source

```bash
go install github.com/kry-oss/awssso@latest
awssso setup-shell
```

## Usage

### Setup

Run once to discover your AWS accounts and roles and generate `~/.aws/config`:

```bash
awssso setup
```

This will:
1. Prompt for your SSO start URL (URL of the *AWS access portal*) and region
2. Open a browser for authentication
3. Discover all accounts and roles you have access to
4. Show an interactive checklist — pick which combinations to add as profiles
5. Write the profiles to `~/.aws/config` using the modern `[sso-session]` format

### Log in and pick a profile

Just run `awssso` with no arguments:

```bash
awssso
```

If you have multiple SSO sessions configured, you'll be asked to pick one first. After authenticating (re-authenticating transparently if the token has expired), a profile picker lets you choose which account/role to activate. The selected profile is exported as `AWS_PROFILE` into your shell session.

> The `awssso login` and `awssso use` subcommands are deprecated — just run `awssso`.

### Logout

Invalidate the cached SSO token for a session:

```bash
awssso logout
```

### Status

Show token validity for all configured SSO sessions and their associated profiles:

```bash
awssso status
```

### Update notifications

If a newer version is available, a banner is printed to stderr after any command:

```
Update available: v1.0.0 → v1.1.0  Run: brew upgrade awssso
```

---

## How shell integration works

`awssso` prints `export AWS_PROFILE=<name>` to stdout. The shell function installed by `awssso init` captures this and evals it, so the variable lands in your current shell session — no subshell, no manual export.

All other output (progress messages, errors) goes to stderr and is shown in the terminal but never evaluated.

---

## Releasing a new version

1. Merge changes to `main`.
2. Tag and push:
   ```bash
   git tag v1.2.3
   git push origin v1.2.3
   ```
3. The [Release workflow](.github/workflows/release.yml) runs GoReleaser, which builds
   darwin/linux × amd64/arm64 archives, publishes a GitHub Release, and writes
   `Formula/awssso.rb` to [kry-oss/homebrew-tap](https://github.com/kry-oss/homebrew-tap).

Tags follow [semver](https://semver.org/) with a `v` prefix. The workflow writes to the tap with a
short-lived token from the kry-oss tap GitHub App (installed only on `kry-oss/homebrew-tap`),
using the org variable `HOMEBREW_TAP_APP_ID` and org secret `HOMEBREW_TAP_APP_PRIVATE_KEY`.

## Security

See [SECURITY.md](SECURITY.md) for how to report vulnerabilities.

## License

[MIT](LICENSE)

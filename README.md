# gh-as

`gh-as` runs GitHub CLI commands as a specified GitHub.com account. It reads the account's saved token and passes it to the child `gh` process through `GH_TOKEN`. The active account in the GitHub CLI configuration stays the same.

The same command works in Command Prompt, PowerShell, Bash, and Zsh on Windows, Linux, and macOS. Install GitHub CLI and make sure `gh` is on your `PATH`.

## Install the latest release

These commands download the binary for your OS and architecture from the [latest GitHub release](https://github.com/nimdaxe/gh-as/releases/latest). GitHub CLI (`gh`) is required to run it.

### Windows (PowerShell)

```powershell
$bin = Join-Path $env:LOCALAPPDATA 'Microsoft\WindowsApps'; Invoke-WebRequest -UseBasicParsing 'https://github.com/nimdaxe/gh-as/releases/latest/download/gh-as.exe' -OutFile (Join-Path $bin 'gh-as.exe')
```

The command installs to your user WindowsApps directory. It must be on your `PATH` to call `gh-as` from PowerShell or Command Prompt.

### Linux x64 (Bash or Zsh)

```bash
(test "$(uname -m)" = x86_64 || { printf 'gh-as for Linux requires x86-64.\n' >&2; exit 1; }; tmp=$(mktemp) && curl -fsSL https://github.com/nimdaxe/gh-as/releases/latest/download/gh-as-linux-amd64 -o "$tmp" && install -Dm755 "$tmp" "$HOME/.local/bin/gh-as" && rm -f "$tmp")
```

Make sure `$HOME/.local/bin` is on your `PATH`, then run `gh-as --help` to verify the installation.

### macOS (Apple Silicon or Intel)

```bash
(case "$(uname -m)" in arm64) arch=arm64 ;; x86_64) arch=amd64 ;; *) printf 'Unsupported macOS architecture\n' >&2; exit 1 ;; esac; mkdir -p "$HOME/.local/bin" && tmp=$(mktemp) && curl -fsSL "https://github.com/nimdaxe/gh-as/releases/latest/download/gh-as-darwin-$arch" -o "$tmp" && install -m 755 "$tmp" "$HOME/.local/bin/gh-as" && rm -f "$tmp")
```

Make sure `$HOME/.local/bin` is on your `PATH`, then run `gh-as --help` to verify the installation.

## Sign in as Alice and Bob

If you have set `GH_TOKEN` or `GITHUB_TOKEN` for this session, clear them before signing in.

1. Run `gh auth login --hostname github.com --web` and authorize it in the browser as **Alice**.
2. Switch the browser session to **Bob**, run `gh auth login --hostname github.com --web` again, and authorize it as Bob. Confirm the account shown in the browser before approving each sign-in.
3. Run `gh auth status --hostname github.com` and confirm both accounts are listed.

## Use gh-as

Pass the GitHub login first, followed by the subcommand and arguments you would pass to `gh`. Replace `Alice` and `Bob` with the actual GitHub logins.

```text
gh-as Alice api --hostname github.com user --jq ".login"
gh-as Bob api --hostname github.com user --jq ".login"
```

Each command prints the login used for that request.

```text
gh-as Alice pr list --repo OWNER/REPO
gh-as Bob repo clone https://github.com/OWNER/REPO.git
```

Replace `OWNER/REPO` with the repository's owner and name. The selected account needs access to a private repository.

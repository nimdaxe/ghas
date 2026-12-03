# ghas

Runs [GitHub CLI](https://cli.github.com/) command (a.k.a. `gh`) as the specified GitHub user.

## About

If you use multiple GitHub.com accounts, you may need to run one `gh` command with your work account and the next with your personal account. By default, GitHub CLI uses the active account, so alternating between accounts means switching it before each command that uses a different login.

`ghas` is a wrapper around GitHub CLI that lets you specify the account for each command. For example, run `ghas Alice pr list` for one account and `ghas Bob pr list` for another. The wrapper passes the selected account's saved token to the child `gh` process through `GH_TOKEN`, leaving the active account unchanged.

![For both Alice and Bob, one ghas command replaces two gh commands: gh auth switch --user followed by gh pr list.](docs/images/ghas-account-selection.png)

The same command works in Command Prompt, PowerShell, Bash, and Zsh on Windows, Linux, and macOS. Install GitHub CLI and make sure `gh` is on your `PATH`.

## Install the latest release

These commands download the binary for your OS and architecture from the [latest GitHub release](https://github.com/nimdaxe/ghas/releases/latest). GitHub CLI (`gh`) is required to run it. The download links require a release that includes the renamed `ghas` binaries.

### 🪟 Windows (PowerShell)

```powershell
$bin = Join-Path $env:LOCALAPPDATA 'Microsoft\WindowsApps'; Invoke-WebRequest -UseBasicParsing 'https://github.com/nimdaxe/ghas/releases/latest/download/ghas.exe' -OutFile (Join-Path $bin 'ghas.exe')
```

The command installs to your user WindowsApps directory. It must be on your `PATH` to call `ghas` from PowerShell or Command Prompt.

### 🐧 Linux x64 (Bash or Zsh)

```bash
(test "$(uname -m)" = x86_64 || { printf 'ghas for Linux requires x86-64.\n' >&2; exit 1; }; tmp=$(mktemp) && curl -fsSL https://github.com/nimdaxe/ghas/releases/latest/download/ghas-linux-amd64 -o "$tmp" && install -Dm755 "$tmp" "$HOME/.local/bin/ghas" && rm -f "$tmp")
```

Make sure `$HOME/.local/bin` is on your `PATH`, then run `ghas --help` to verify the installation.

### 🍏 macOS (Apple Silicon or Intel)

```bash
(case "$(uname -m)" in arm64) arch=arm64 ;; x86_64) arch=amd64 ;; *) printf 'Unsupported macOS architecture\n' >&2; exit 1 ;; esac; mkdir -p "$HOME/.local/bin" && tmp=$(mktemp) && curl -fsSL "https://github.com/nimdaxe/ghas/releases/latest/download/ghas-darwin-$arch" -o "$tmp" && install -m 755 "$tmp" "$HOME/.local/bin/ghas" && rm -f "$tmp")
```

Make sure `$HOME/.local/bin` is on your `PATH`, then run `ghas --help` to verify the installation.

## Sign in as Alice and Bob

If you have set `GH_TOKEN` or `GITHUB_TOKEN` for this session, clear them before signing in.

1. Run `gh auth login --hostname github.com --web` and authorize it in the browser as **Alice**.
2. Switch the browser session to **Bob**, run `gh auth login --hostname github.com --web` again, and authorize it as Bob. Confirm the account shown in the browser before approving each sign-in.
3. Run `gh auth status --hostname github.com` and confirm both accounts are listed.

## Use ghas

Pass the GitHub login first, followed by the subcommand and arguments you would pass to `gh`. Replace `Alice` and `Bob` with the actual GitHub logins.

```text
ghas Alice api --hostname github.com user --jq ".login"
ghas Bob api --hostname github.com user --jq ".login"
```

Each command prints the login used for that request.

```text
ghas Alice pr list --repo OWNER/REPO
ghas Bob repo clone https://github.com/OWNER/REPO.git
```

Replace `OWNER/REPO` with the repository's owner and name. The selected account needs access to a private repository.

## AI agent skill

This repository includes an [APM skill for AI agents](agent-packages/ghas/.apm/skills/ghas/SKILL.md), distributed as the [`ghas` package](agent-packages/ghas/apm.yml).

When an agent needs to run a GitHub CLI command on GitHub.com, the skill tells it to use `ghas <login> <command>`. If you already specified a GitHub login for the task, the agent uses it. If the login is missing or ambiguous, the agent asks which account to use and waits for your answer. It uses that account for subsequent commands in the same task unless you choose another one.

The skill requires the `ghas` binary on the agent's `PATH`. If it is unavailable, the agent points you to the [installation instructions](#install-the-latest-release).

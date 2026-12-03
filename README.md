# gh-as

`gh-as` is a shell function that runs a GitHub CLI command as a specified GitHub.com account. It retrieves that account's saved token, sets `GH_TOKEN` for the duration of the command, and restores the previous value afterward. The active account in the GitHub CLI configuration stays the same.

## Sign in as Alice and Bob

Open PowerShell on Windows or Bash or Zsh on Linux with GitHub CLI installed. If you have set `GH_TOKEN` or `GITHUB_TOKEN` for this session, clear them before signing in.

1. Run `gh auth login --hostname github.com --web` and complete the browser authorization while signed in as **Alice**.
2. Switch the browser session to **Bob**, run `gh auth login --hostname github.com --web` again, and complete the authorization as Bob. Confirm which GitHub account the browser shows before approving each sign-in.
3. Run `gh auth status --hostname github.com` and confirm that both accounts are listed. Use the actual GitHub logins in place of `Alice` and `Bob` in the examples below.

## Install in one command

### Windows

Paste the entire block into the PowerShell edition where you want to use `gh-as`. It appends the function to the current user's all-hosts profile (`$PROFILE.CurrentUserAllHosts`), creating the profile and its directory if needed. If the profile already defines `gh-as`, the installer leaves that definition in place. Run the same block in each edition if you use both Windows PowerShell 5.1 and PowerShell 7.

```powershell
& {
    $profilePath = $PROFILE.CurrentUserAllHosts
    if (Test-Path -LiteralPath $profilePath) {
        $profileContents = Get-Content -LiteralPath $profilePath -Raw -ErrorAction Stop
        if ($profileContents -match '(?im)^\s*function\s+(?:global:)?gh-as\s*\{') {
            Write-Output "gh-as is already defined in $profilePath"
            return
        }
    }

    $profileDirectory = Split-Path -Parent $profilePath
    New-Item -ItemType Directory -Path $profileDirectory -Force -ErrorAction Stop | Out-Null

    $definition = @"
function gh-as {
    `$login, `$ghArgs = `$args
    if (-not `$login -or -not `$ghArgs) {
        throw 'Usage: gh-as <github-login> <gh-command> [arguments]'
    }

    `$previousToken = `$env:GH_TOKEN
    try {
        `$token = gh auth token --hostname github.com --user `$login
        if (`$LASTEXITCODE -ne 0 -or -not `$token) {
            throw "Could not retrieve the GitHub token for '`$login'."
        }

        `$env:GH_TOKEN = `$token
        gh @ghArgs
    } finally {
        `$env:GH_TOKEN = `$previousToken
    }
}
"@

    Add-Content -LiteralPath $profilePath -Value ([Environment]::NewLine + $definition) -ErrorAction Stop
    Write-Output "Installed gh-as in $profilePath"
}
```

Open a new PowerShell session or load the profile in the current one with `. $PROFILE.CurrentUserAllHosts`. Run `Get-Command gh-as` to confirm that PowerShell can find the function.

### Linux

Paste the entire block into an interactive Bash or Zsh session. It appends the function to `~/.bashrc` for Bash or to `$ZDOTDIR/.zshrc` for Zsh (`~/.zshrc` by default). Running the installer again skips a function definition already in that file.

```bash
(
    if [ -n "${ZSH_VERSION:-}" ]; then
        profile_path="${ZDOTDIR:-$HOME}/.zshrc"
    elif [ -n "${BASH_VERSION:-}" ]; then
        profile_path="$HOME/.bashrc"
    else
        printf 'Run this installer from Bash or Zsh.\n' >&2
        exit 1
    fi

    if [ -f "$profile_path" ] &&
        grep -Eq '^[[:space:]]*(function[[:space:]]+)?gh-as[[:space:]]*(\([[:space:]]*\)|\{)' "$profile_path"; then
        printf 'gh-as is already defined in %s\n' "$profile_path"
        exit 0
    fi

    cat >> "$profile_path" <<'GH_AS_EOF' || exit 1

gh-as() {
    if [ "$#" -lt 2 ]; then
        printf 'Usage: gh-as <github-login> <gh-command> [arguments]\n' >&2
        return 2
    fi

    local login token
    login=$1
    shift

    if ! token=$(gh auth token --hostname github.com --user "$login") || [ -z "$token" ]; then
        printf "Could not retrieve the GitHub token for '%s'.\n" "$login" >&2
        return 1
    fi

    GH_TOKEN="$token" gh "$@"
}
GH_AS_EOF
    printf 'Installed gh-as in %s\n' "$profile_path"
)
```

Open a new interactive shell, or load the file in the current shell with `source ~/.bashrc` in Bash or `source "${ZDOTDIR:-$HOME}/.zshrc"` in Zsh. Run `type gh-as` to confirm that the function is available.

## Use gh-as

Pass the GitHub login first, followed by the arguments you would normally pass to `gh`.

**Simple test to return login of the user the gh-command is executed under**
```shell
gh-as Alice api --hostname github.com user --jq '.login'
gh-as Bob api --hostname github.com user --jq '.login'
```

**Usage examples**
```shell
gh-as Alice pr list --repo OWNER/REPO
gh-as Bob repo clone https://github.com/OWNER/REPO.git
```

The first two commands show the login used for each request. Replace `OWNER/REPO` with the repository's owner and name. The selected account needs access to a private repository.

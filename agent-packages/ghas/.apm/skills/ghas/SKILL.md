---
name: ghas
description: Run GitHub CLI commands on github.com under the GitHub account the user selects.
---

# Run GitHub CLI commands with ghas

1. Use the GitHub login the user explicitly selected for the current task. If the login is missing or ambiguous, ask “Which GitHub login should I use for this task?” and wait for the answer before running any GitHub CLI command.
2. Run `ghas <login> <command> [arguments]` from a shell where the binary is on PATH. Replace the leading `gh` with `ghas <login>` and preserve the original subcommand, flags, and arguments. For example, if the user selects Alice:

   ```shell
   ghas Alice pr list --repo OWNER/REPO
   ```

3. Reuse the selected login for subsequent commands in the same task unless the user selects a different account. Treat the active account and repository owner as separate from the user's account choice.
4. If the binary is unavailable, recommend installing it from the [ghas repository](https://github.com/nimdaxe/ghas.git) by following the Windows, Linux, or macOS instructions in its README. If the selected account fails authentication, report the failure and ask the user to sign in or choose another account. Pause the affected commands until the issue is resolved.

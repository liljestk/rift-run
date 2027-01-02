# Rift Run development

Read DESIGN.md and CODING_STANDARDS.md first. Keep replies short.
Run npm run check after the last edit. Report failures and warnings.
Run gofmt on Go changes and Prettier on browser changes.
Update DESIGN.md when rules or architecture change. Keep setup in README.md.
Keep generated builds, dependencies, credentials and player data out of git.
Never modify reference projects as part of game work.

## Development only

Restart or update the local game immediately, even during active sessions.
Always rebuild and restart the local game when done if needed, and push completed commits to GitHub.
Development saves are disposable. Skip backups and legacy save migrations when updating.
Reset local game data as needed.

Before going live, replace this section with rules for protecting active sessions,
backing up player data and migrating saves.

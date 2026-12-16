# Contributing

Thanks for considering a contribution.

## Development

1. Install the pinned tools with `mise install`.
2. Run `task setup`.
3. Make the smallest focused change that solves the problem.
4. Add or update tests.
5. Run `task check`.

## Commit messages

Use **Gitmoji + Conventional Commits**:

```text
✨ feat(http): add request timeout middleware
🐛 fix(config): reject invalid port values
♻️ refactor(app): simplify dependency wiring
📝 docs: explain local configuration
```

Format: `<gitmoji> <type>(<scope>): <description>`.

## Pull requests

Explain the motivation, summarize the implementation, and include test results. Avoid unrelated formatting or dependency changes.

# unsubz

CLI to unsubscribe from email lists across Gmail, Outlook, and IMAP. Uses hexagonal architecture.

## Quick Start

```bash
make build
./unsubz init
./unsubz add gmail   # or outlook, imap
./unsubz scan
./unsubz list
./unsubz unsubscribe <id>
```

## Structure (Hexagonal)

```
cmd/main.go              # Entry point
src/
├── cli/                 # Driving adapter (CLI commands)
├── config/              # Configuration
├── di/                  # Dependency injection / wiring
├── domain/              # Core
│   ├── models/
│   ├── interactors/     # Use cases + port interfaces
│   └── unsubscriber/    # List-Unsubscribe parsing
├── adapters/            # Driven adapters
│   ├── email/          # Gmail, Outlook, IMAP (stubs)
│   ├── browser/        # chromedp (stub)
│   ├── executor/       # OneClick POST, mailto, landing page
│   ├── auth/           # OAuth flows (stub)
│   └── storage/        # File-based account store
```

## Status

- **Scaffolded**: Domain, interfaces, CLI, DI
- **Stubs**: Gmail, Outlook, IMAP, OAuth, chromedp (ready for implementation)
- **Working**: One-click POST executor, List-Unsubscribe parser, file store

## Next Steps

1. Implement Gmail API adapter (`google.golang.org/api/gmail/v1`)
2. Implement Outlook adapter (Microsoft Graph + device code)
3. Implement IMAP adapter (`github.com/emersion/go-imap`)
4. Implement OAuth flows in `adapters/auth`
5. Implement chromedp in `adapters/browser` for landing-page flows

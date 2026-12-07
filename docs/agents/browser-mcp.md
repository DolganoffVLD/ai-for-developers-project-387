# Browser MCP

`.mcp.json` declares both servers. Their tools appear only in a session started
after the user approved the project servers; if they are missing, ask the user
to restart the session.

## Which server

- **Playwright MCP** (`playwright`): walk user flows and act as a user, such as
  a guest booking a slot or the owner viewing upcoming bookings. Drive it by
  `browser_snapshot` refs; each action prints the Playwright code, ready to move
  into `frontend/e2e/`.
- **Chrome DevTools MCP** (`chrome-devtools`): diagnose. Network requests,
  console messages with source-mapped stacks, page state, performance.

## Before you start

Run `mise run dev`, then open `http://127.0.0.1:$VITE_PORT` (5173 by default).
Vite proxies `/api` to the backend; bookings you create land in the dev
database (`$DATABASE_PATH`).

## Machine requirements

- Playwright MCP runs Chromium installed by `mise install`
  (`--browser chromium`).
- Chrome DevTools MCP runs the system Google Chrome (stable). Without it, use
  Playwright MCP only.
- Both start through `npx` with a pinned version: the first run needs npm
  access.

## Upgrading versions

`@playwright/mcp` bundles its own Playwright, so after bumping it or
`@playwright/test` the Chromium revisions can diverge. Compare the `chromium`
revision in `node_modules/playwright-core/browsers.json` with the one in
`https://unpkg.com/playwright-core@<ver>/browsers.json`, where `<ver>` comes
from `npm view @playwright/mcp@<version> dependencies`. On a mismatch, run
`npx -y @playwright/mcp@<version> install-browser chromium` or pick an MCP
version that matches `@playwright/test`.

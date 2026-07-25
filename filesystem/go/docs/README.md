# Interactive MCP docs

Open in a browser (no server required):

```bash
open filesystem/go/docs/index.html
```

Or double-click `index.html`.

## Features

- Tabs for **Server**, **Client**, and **Host**
- Per-file source on the left, explanations on the right
- **Hover code** → highlights matching explanation + floating tooltip
- **Hover explanation** → highlights matching code lines (and scrolls them into view)
- **Click** either side to pin the highlight

## Regenerating after code changes

```bash
cd filesystem/go/docs
node generate.mjs
```

That rebuilds `content.global.js` from the live Go sources plus [`annotations.mjs`](annotations.mjs).

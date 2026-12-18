---
description: Start (or restart) the save watcher so every saved practice file offers marking
---

Start the save watcher as described in CLAUDE.md under "The save watcher":
stop any monitor of it that is still running in this session, then start a
new Monitor with `bash .claude/watch-saves.sh`, description
"Go practice saves", timeout_ms 1800000.

Reply with one line: the watcher is on, and saving a `.go` file or an
`answers.md` will bring a marking offer.

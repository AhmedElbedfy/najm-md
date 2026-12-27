# appdata

Version: 0.5.0
Code-SHA256: b34491b2c9d19ede05efe1ed2f7f4f274c99325f5541504537df291940bf2ae5

**What it does:** the folder Najm keeps for itself (`%APPDATA%\Najm`): state, unsaved text, history and trash. One fsguard is rooted there and every write is atomic.

**Files:** `appdata.go`. Tested through `history`, `trash` and `viewer`.

**Interface:** `Open(path)`, `Dir.Write`, `Read`, `WriteJSON`, `ReadJSON`, `Remove`, `Rename`, `Make`, `Clear`, `CleanTemp`, `Exists`, `List`, `Path`, `Close`; `Key(path)` names a document without showing its path in a file name.

**How to change it:** a nil `*Dir` must stay safe: every call returns `ErrOff`, so Najm still reads and saves files when the folder is unusable.

**Gotchas:** `Key` ignores case on Windows, like Windows does. Changing `Key` orphans everybody's history and unsaved text. This package doesn't encrypt: `history`, `trash` and `drafts` hand it bytes that are already sealed when the file is locked.

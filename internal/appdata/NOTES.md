# appdata

Version: 0.3.0
Code-SHA256: 67d8249866d970c09b649edc954b1ca326ba1ef42bbd5f66a5c009df1c9a9e15

**What it does:** the folder Najm keeps for itself (`%APPDATA%\Najm`): state, unsaved text, history and trash. One fsguard is rooted there and every write is atomic.

**Files:** `appdata.go`. Tested through `history`, `trash` and `viewer`.

**Interface:** `Open(path)`, `Dir.Write`, `Read`, `WriteJSON`, `ReadJSON`, `Remove`, `Rename`, `Exists`, `List`, `Path`, `Close`; `Key(path)` names a document without showing its path in a file name.

**How to change it:** a nil `*Dir` must stay safe: every call returns `ErrOff`, so Najm still reads and saves files when the folder is unusable.

**Gotchas:** `Key` ignores case on Windows, like Windows does. Changing `Key` orphans everybody's history and unsaved text. Nothing here is encrypted; that comes with the lock in v0.4.

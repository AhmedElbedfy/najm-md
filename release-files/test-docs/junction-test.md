# Junction test

Run `make-junction.cmd` in this folder first. It creates a junction named `outside-link` that points to `..\outside-folder`, which is outside this folder.

Both checks below must be refused:

1. Picture through the junction (should show a dashed empty box, not a gold bar):

![through junction](outside-link/secret.png)

2. [Link through the junction](outside-link/secret.md) (should show "That file isn't in this folder" or "not allowed").

Delete the junction afterwards with `rmdir outside-link` (this removes only the junction, not the folder it points to).

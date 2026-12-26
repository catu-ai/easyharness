Repo Help

Use `harness repo init --dry-run` to list planned actions as JSON. To read
the text edits, run `harness repo instructions install --diff` or
`harness repo skills install --diff`. Replace `install` with `uninstall` to
preview removal. Use the intended target options and choose one preview
flag. Both modes leave files untouched. A successful empty diff means
there are no text changes.

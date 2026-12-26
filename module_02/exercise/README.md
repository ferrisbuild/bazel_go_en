# Exercise for module 2

The project from module 1, now with several packages: Bazel 9.3.1, `rules_go` 0.63.0 and Go 1.27.3. You do not need Go installed for the Bazel commands. This time there is a `go.mod`, as in a real repository; Bazel does not read it.

```
MODULE.bazel                    rules_go and the Go version
go.mod                          module example.com/course
cmd/greet/                      go_library + go_binary with embed
cmd/farewell/                   go_binary with srcs
greetings/                      public go_library, two files
greetings/internal/format/      go_library visible only from greetings
```

## Tasks

Before each command, write down what you expect to see. Then run it.

1. **Build and run.** `bazel run //cmd/greet -- YourName es` and `bazel run //cmd/farewell -- YourName`.
2. **The packages.** `bazel query //...`. If you have Go, `go list ./...`. Match each label with its import path.
3. **What it depends on.** `bazel query "kind(go_library, deps(//cmd/greet))"`. Repeat it without `kind(...)`: what else shows up?
4. **Who uses it.** `bazel query "rdeps(//..., //greetings/internal/format)"` and `bazel query "rdeps(//..., //greetings)"`. Why is the second list shorter?
5. **The forbidden import.** In `cmd/farewell/main.go`, import `example.com/course/greetings/internal/format` and use `format.Capitalize(name)`. Add `//greetings/internal/format` to its `deps` and build. Read the error. If you have Go, also run `go build ./...`.
6. **The trap.** Without undoing task 5, change the visibility of `format` to `//visibility:public` and build. What happened to the `internal` rule? Undo tasks 5 and 6.
7. **Private by default.** Remove `visibility` from `greetings/BUILD.bazel` and build `//cmd/greet`. Restore the line.
8. **Narrower.** Change the visibility of `format` to `//greetings:__pkg__` and build everything. Does it still work? When would it stop working?
9. **What gets recompiled.** Change the string `"."` in `format.Phrase` and run `bazel build //...`: read the `processes` line. Repeat by changing `"Bonjour"` in `greetings/languages.go`. To see the actions: `--execution_log_json_file=/tmp/m02.json` and `jq -r '[.mnemonic, .targetLabel] | @tsv' /tmp/m02.json`.
10. **From clean.** `bazel clean && bazel build //...`. With the execution log, separate the time of your code from that of the tool and the standard library. Write the number down: module 5 comes back to it.
11. **The two shapes.** Convert `cmd/farewell` to the shape of `cmd/greet`: a private `go_library` and a `go_binary` with `embed`.
12. Add the package `greetings/internal/languages`, move `template` there (exporting it) and write its `BUILD.bazel` with the correct visibility.

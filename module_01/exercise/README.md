# Module 1 Exercise

An ordinary Go project with Bazel added on top: Bazel 9.3.1, `rules_go` 0.63.0 and Go 1.27.3. You do not need Go installed: Bazel downloads it. There is no `go.mod` for that single reason; in a real repository it stays.

```
MODULE.bazel            rules_go and the Go version
cmd/greet/              a two-file binary, and its variant without cgo
cmd/formal/             a binary that imports a package from the repository
cmd/where/              prints its working directory and the user's
greetings/              a go_library
```

The first build downloads `rules_go` and the Go SDK, and compiles the standard library: allow a minute.

## Tasks

Before each command, write down what you expect to see. Then run it.

1. **Build and run.** `bazel run //cmd/greet -- YourName`. Then `bazel build //cmd/greet` twice in a row and compare the `Elapsed time` and `processes` lines.
2. **The two dashes.** `bazel run //cmd/greet --help-me` and `bazel run //cmd/greet -- --help-me`. Who receives the option in each case?
3. **What ran.** `bazel clean`, and `bazel build //cmd/greet --execution_log_json_file=/tmp/m01.json`. With `jq -r '[.mnemonic, .metrics.totalTime] | @tsv' /tmp/m01.json`, sort the actions by time. How much of it is your code?
4. **Your day to day.** Change the greeting text in `cmd/greet/greet.go` and build. How many processes, and which ones? Add only a comment and repeat.
5. **Where it ends up.** Run the binary from `bazel-bin`. Ask for the path with `bazel cquery //cmd/greet --output=files`.
6. **`bazel run` and the directory.** `cd cmd && bazel run //cmd/where`, and then `../bazel-bin/cmd/where/where_/where`. Compare the two lines of each output and read `userDir` in `cmd/where/main.go`.
7. **Undeclared file.** Remove `"greet.go"` from `srcs` in `cmd/greet/BUILD.bazel` and build `//cmd/greet`. Read the error and restore the line.
8. **Undeclared dependency.** Remove `deps` from `cmd/formal/BUILD.bazel` and build `//cmd/formal`. Restore it. Then remove `importpath` from `greetings/BUILD.bazel` and repeat: what does the message say, and why is it misleading? Restore it, remove `visibility` and repeat.
9. **Reproducible.** `shasum -a 256` of the binary, `bazel clean`, build, and `shasum` again.
10. **Stack traces and metadata.** `bazel-bin/cmd/where/where_/where panic` and read the path in the trace. If you have Go installed, copy the exercise to another directory, add a `go.mod` with `module example.com/course`, build with `go build -o where_go ./cmd/where` and compare the trace and the output of `go version -m` for the two binaries.
11. **cgo.** `otool -L bazel-bin/cmd/greet/greet_/greet` (on Linux, `ldd`). Build `//cmd/greet:greet_pure` and repeat with its binary. Which libraries disappear?
12. **Another configuration.** After building `greet_pure`, look at `ls bazel-bin/cmd/greet/` and `readlink bazel-bin`. Where is the first binary now? Build `//cmd/greet` again.
13. Add a third binary `cmd/farewell` that uses a new function from `//greetings`. Write its `BUILD.bazel` by hand.

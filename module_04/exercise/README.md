# Module 4 exercise

The project from module 3, now with a third-party module (`rsc.io/quote`): Bazel 9.3.1, `rules_go` 0.66.0, Gazelle 0.55.0 and Go 1.27.3. You do not need Go installed: where it says `go …`, you can use `bazel run @rules_go//go -- …`.

```
MODULE.bazel            go_deps.from_file and use_repo
go.mod, go.sum          your dependencies, as always
BUILD.bazel             the //:gazelle target
cmd/greet/              imports rsc.io/quote
cmd/farewell/           no external dependencies
greetings/              the packages from module 3
```

## Tasks

Before each command, write down what you expect to see. Then run it.

1. **Build and run.** `bazel run //cmd/greet -- "your name"`.
2. **The label.** Open `cmd/greet/BUILD.bazel`. Who wrote the external dependency? Look at what is behind it with `bazel query --output=build @io_rsc_quote//:quote`.
3. **Without `use_repo`.** Delete the `use_repo` line from `MODULE.bazel` and build. Read the error and fix it with one command, without writing the line by hand.
4. **An indirect one.** Import `rsc.io/sampler` in `cmd/greet/main.go` and call `sampler.Hello()`. Run `go build ./...`, then Gazelle and `bazel build //...`. Fix it with two commands and look at what changed in `go.mod` and in `MODULE.bazel`.
5. **Two versions.** Compare `go list -m all` with `bazel mod show_repo @@gazelle++go_deps+org_golang_x_text`. Which version of `x/text` does each one use, and why?
6. **A new module.** Add `github.com/google/uuid` with the three commands of the daily workflow and use it in `cmd/farewell`.
7. **Without `go.mod`.** In a copy of the exercise, delete `go.mod` and `go.sum`. Declare the modules with `go_deps.module` in a `go.MODULE.bazel` included from `MODULE.bazel`, and add `# gazelle:prefix` to the root `BUILD.bazel`. Start by declaring only `quote` and read the error. What stopped working at the end?
8. **From clean.** `bazel clean && bazel build //...`. Compare processes and time with module 3.

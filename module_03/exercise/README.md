# Exercise for module 3

The project from module 2 with Gazelle installed: Bazel 9.3.1, `rules_go` 0.66.0, Gazelle 0.55.0 and Go 1.27.3. You do not need Go installed. Every `BUILD.bazel` under `cmd/` and `greetings/` was written by Gazelle.

```
MODULE.bazel                  rules_go and gazelle
BUILD.bazel                   the //:gazelle target
go.mod                        the prefix of the imports comes from here
cmd/greet, cmd/farewell       the two programs
greetings/                    the public package
greetings/internal/format/    the internal package
greetings/daytime/            the new package of this module
```

## Tasks

Before each command, write down what you expect to see. Then run it.

1. **Build and run.** `bazel run //cmd/farewell -- YourName`.
2. **From scratch.** Delete the `BUILD.bazel` files under `cmd/` and `greetings/` (not the root one) and run `bazel run //:gazelle`. Look at `git status` and `git diff`: what changed with respect to what was there?
3. **Without a prefix.** Rename `go.mod`, repeat task 2 and read the message. Look at the `importpath` it wrote. Restore `go.mod` and run Gazelle again.
4. **A new package.** Create `greetings/emoji/emoji.go` with a function and use it from `cmd/greet/main.go`. Build without running Gazelle and read the error. Run `bazel run //:gazelle -- -mode=diff`, then without `-mode=diff`, and build.
5. **Your edit.** `greetings/daytime/BUILD.bazel` has its visibility changed by hand. Run Gazelle: is it still there? Change it to `["//visibility:private"]` and build: who stops building?
6. **What is not yours.** Add `"//greetings/daytime"` by hand to the `deps` of `greetings/BUILD.bazel` and run `-mode=diff`. Then mark it with `# keep` and repeat.
7. **In CI.** Remove an import from a `main.go` without running Gazelle. With what code does `bazel run //:gazelle -- -mode=diff` exit? Write the line you would put in your continuous integration.
8. **The cost.** `bazel clean && bazel run //:gazelle` and again `bazel run //:gazelle`. Compare the timings.

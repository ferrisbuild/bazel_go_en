# Module 3: Gazelle

In module 2 you wrote one `BUILD.bazel` per package by hand. This module introduces Gazelle, the program that generates and maintains them from your Go code.

All the evidence was run on 2026-12-27 with Bazel 9.3.1, `rules_go` 0.66.0, Gazelle 0.55.0 and Go 1.27.3 on macOS 26 arm64, with no Go installed on the machine, on the workspace in `exercise/` and with `--disk_cache=`. The timings are from that machine: trust the proportions. Nothing was measured on Linux or with remote execution.

## 0. What you wrote by hand

The `BUILD.bazel` of `greetings` from module 2:

```starlark
go_library(
    name = "greetings",
    srcs = [
        "greetings.go",
        "languages.go",
    ],
    importpath = "example.com/course/greetings",
    visibility = ["//visibility:public"],
    deps = ["//greetings/internal/format"],
)
```

The files, the import path and the dependencies are already in your Go code (`package greetings`, `import "example.com/course/greetings/internal/format"`). A program can read them.

## 1. Installing Gazelle

Two changes. In `MODULE.bazel`:

```starlark
bazel_dep(name = "rules_go", version = "0.66.0")
bazel_dep(name = "gazelle", version = "0.55.0")
```

`rules_go` goes from 0.63.0 to 0.66.0: with 0.63.0, Gazelle 0.55.0 does not build with Go 1.27.3 (`export data version 5 is greater than maximum supported version 2`). I did not try 0.64 or 0.65.

And one target in the root `BUILD.bazel`:

```starlark
load("@gazelle//:def.bzl", "gazelle")

gazelle(name = "gazelle")
```

Gazelle is a program written in Go. That target builds it with Bazel and runs it on your repository.

**The prefix comes from `go.mod`.** To write each `importpath`, Gazelle reads the line `module example.com/course`. It is the first time in the course that Bazel uses `go.mod`. Without it:

```
$ bazel run //:gazelle
gazelle: …/cmd/farewell: go prefix is not set, so importpath can't be determined for rules. Set a prefix with a '# gazelle:prefix' comment or with -go_prefix on the command line
```

and the `go_library` rules it writes come out with `importpath = ""`.

## 2. Generating the BUILD files

After deleting the four `BUILD.bazel` files from module 2:

```
$ bazel run //:gazelle
$ bazel build //...
INFO: Build completed successfully, 114 total actions
$ git status --short
 M cmd/farewell/BUILD.bazel
```

Gazelle prints nothing: it writes. Of the four, three come out byte for byte identical to the hand-written ones, including the visibility of `internal`:

```starlark
go_library(
    name = "format",
    srcs = ["format.go"],
    importpath = "example.com/course/greetings/internal/format",
    visibility = ["//greetings:__subpackages__"],
)
```

The one that changes is `cmd/farewell`, which module 2 left in the short shape. Gazelle always generates the other one:

```starlark
go_library(
    name = "farewell_lib",
    srcs = ["main.go"],
    importpath = "example.com/course/cmd/farewell",
    visibility = ["//visibility:private"],
    deps = ["//greetings"],
)

go_binary(
    name = "farewell",
    embed = [":farewell_lib"],
    visibility = ["//visibility:public"],
)
```

(`git status` also shows `MODULE.bazel.lock`, which changes when Gazelle is installed.)

## 3. Your daily flow with Gazelle

You add a package `greetings/daytime` and import it from `cmd/farewell/main.go`. Without running Gazelle:

```
$ bazel build //...
compilepkg: missing strict dependencies:
	…/cmd/farewell/main.go: import of "example.com/course/greetings/daytime"
No dependencies were provided.
```

With Gazelle:

```
$ bazel run //:gazelle
$ bazel run //cmd/farewell -- Gopher
See you later, Gopher.
Good evening.
```

It did two things: it wrote `greetings/daytime/BUILD.bazel` and added `"//greetings/daytime"` to the `deps` of `farewell_lib`.

**The cycle:** you change files or imports, `bazel run //:gazelle`, you build.

## 4. What Gazelle respects

**Your edits are kept.** After changing the visibility of `daytime` by hand to `["//cmd:__subpackages__"]` and running Gazelle again, the line stays the same.

**What comes from your code, it corrects.** After adding `"//greetings/daytime"` by hand to the `deps` of `greetings`, which does not import it:

```
$ bazel run //:gazelle -- -mode=diff
-    deps = [
-        "//greetings/daytime",
-        "//greetings/internal/format",
-    ],
+    deps = ["//greetings/internal/format"],
```

**`# keep` protects a line.** With `"//greetings/daytime",  # keep`, the same `-mode=diff` proposes nothing and exits with 0.

| Who | What it maintains |
|---|---|
| Gazelle | `srcs`, `importpath`, `deps`, `embed` |
| You | the `visibility` you change, lines with `# keep` |

Also measured: an attribute Gazelle does not know (`x_defs`) is kept.

## 5. Gazelle in continuous integration

With `-mode=diff`, Gazelle does not write: it shows what would change and, if there is anything, exits with 1.

```
$ bazel run //:gazelle -- -mode=diff
--- cmd/farewell/BUILD.bazel
+++ cmd/farewell/BUILD.bazel
-    deps = ["//greetings"],
+    deps = [
+        "//greetings",
+        "//greetings/daytime",
+    ],
$ echo $?
1
```

That command in CI catches a new import whose `BUILD` file was not updated.

**Gazelle gets built too.**

| What | Time |
|---|---|
| `bazel run //:gazelle`, everything built | 0.12 s |
| `bazel clean && bazel run //:gazelle` | 34.2 s, 114 processes |

Careful: `//...` now includes `//:gazelle`, so `bazel clean && bazel build //...` builds it too: 41.6 s and 130 processes, against 0.64 s and 22 processes with Gazelle already built.

From clean, all of Gazelle has to be built, on top of the `rules_go` tool and the standard library. It is the cost of every clean machine in CI; module 5 comes back to it.

## 6. Quick guide

| Task | With Gazelle |
|---|---|
| New package or import | `bazel run //:gazelle` |
| Prefix of the imports | `module …` in `go.mod` |
| See what would change | `bazel run //:gazelle -- -mode=diff` |
| Check it in CI | `-mode=diff` exits with 1 |
| Protect a line of yours | `# keep` |

## 7. What you take away, and what comes next

- Go `BUILD.bazel` files are generated by Gazelle from your code, and they come out the same as the ones you already know how to read.
- Your cycle: change code, run Gazelle, build.
- Your edits are kept, except what comes from the code.
- `-mode=diff` watches over it in CI.

Module 4 covers external dependencies: third-party modules.

What is inside the rules Gazelle writes is in the "Bazel Uncovered" series, on the same channel.

## 8. Questions

1. Where does Gazelle get the `importpath` of each `go_library`? What happens if `go.mod` is missing?
2. Of the four `BUILD.bazel` files from module 2, which one changed when they were regenerated, and why?
3. You add an import and build without running Gazelle. What error do you see, and which two things are missing?
4. You change a `visibility` by hand and run Gazelle. What happens? And if you add by hand a `deps` entry the code does not import?
5. What is `# keep` for? Give a case where you would need it.
6. What does `-mode=diff` do, and with what code does it exit? Where would you put it?
7. Why does the first run of Gazelle on a clean machine take much longer than the following ones?

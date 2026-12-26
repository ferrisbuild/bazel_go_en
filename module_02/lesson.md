# Module 2: Packages, importpath and Visibility

The project from module 1 has grown: it is now several Go packages, one of them internal. This module explains how that is written in Bazel and what changes in your day to day.

All the evidence was run on 2026-12-26 with Bazel 9.3.1, `rules_go` 0.63.0 and Go 1.27.3 on macOS 26 arm64, on the workspace in `exercise/`, with no Go installed on the machine and with `--disk_cache=`. The `go` commands were run with the Go that Bazel downloaded, on a copy of the exercise without the `BUILD.bazel` files. The timings are from that machine: trust the proportions. Nothing was measured on Linux or with remote execution.

## 0. Your project grows

```
exercise/
├── cmd/
│   ├── farewell/main.go
│   └── greet/main.go
├── go.mod
└── greetings/
    ├── greetings.go
    ├── internal/format/format.go
    └── languages.go
```

Two programs, a `greetings` package with two files and, inside it, an internal package `format`. This time there is a `go.mod`, as in any real repository.

```
$ go list ./...
example.com/course/cmd/farewell
example.com/course/cmd/greet
example.com/course/greetings
example.com/course/greetings/internal/format
```

Four packages: one per directory. Their full name is the `module` line of `go.mod` plus the path of the directory.

## 1. One directory, one package, one go_library

Every directory that is a Go package gets its `BUILD.bazel`. `greetings/BUILD.bazel`:

```starlark
load("@rules_go//go:def.bzl", "go_library")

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

- `srcs`: the files of the package.
- `importpath`: the name others import it by. It is the same sum Go does: `module example.com/course` from `go.mod`, plus `greetings`. Bazel does not read `go.mod` for this: you write it, and it has to match the `import` (module 1, section 4).
- `deps`: the packages its code imports.

Two reminders. In a real project these files are generated and maintained by Gazelle (module 3). And `go.mod`, in this course, stays: your editor and `gopls` keep using it.

## 2. The package graph

`cmd/farewell/BUILD.bazel` declares a single dependency:

```starlark
go_binary(
    name = "farewell",
    srcs = ["main.go"],
    deps = ["//greetings"],
)
```

`format` ends up inside the binary, but `farewell` does not import it, so it does not declare it. In `deps` goes what your code imports directly.

What a program depends on:

```
$ go list -deps ./cmd/greet | grep example
example.com/course/greetings/internal/format
example.com/course/greetings
example.com/course/cmd/greet
$ bazel query "kind(go_library, deps(//cmd/greet))"
//cmd/greet:greet_lib
//greetings:greetings
//greetings/internal/format:format
```

`deps(X)` is everything X needs; `kind(go_library, …)` keeps only the `go_library` targets. Without the filter you also get the files and the pieces of `rules_go`.

Who uses a package, the question you ask before changing a signature:

```
$ bazel query "rdeps(//..., //greetings/internal/format)"
//cmd/farewell:farewell
//cmd/greet:greet
//cmd/greet:greet_lib
//greetings:greetings
//greetings/internal/format:format
```

`rdeps(universe, X)` is everything that, inside the universe, depends on X directly or indirectly (X included).

## 3. internal and visibility

In Go, a package under an `internal/` directory can only be imported from the tree that contains that directory. If `cmd/farewell`, which is outside `greetings/`, imports `format`:

```
$ go build ./...
package example.com/course/cmd/farewell
	cmd/farewell/main.go:8:2: use of internal package example.com/course/greetings/internal/format not allowed
```

In Bazel that protection is written in `visibility`:

```starlark
go_library(
    name = "format",
    srcs = ["format.go"],
    importpath = "example.com/course/greetings/internal/format",
    visibility = ["//greetings:__subpackages__"],
)
```

With that value, the same forbidden import (and `//greetings/internal/format` in the `deps` of `farewell`) fails before compiling anything:

```
$ bazel build //cmd/farewell
ERROR: …/cmd/farewell/BUILD.bazel:3:10: in go_binary rule //cmd/farewell:farewell: Visibility error:
target '//greetings/internal/format:format' is not visible from
target '//cmd/farewell:farewell'
```

**The trap.** Bazel does not know Go's `internal` rule: it only obeys `visibility`. With `visibility = ["//visibility:public"]` on `format`, that same state builds:

```
$ bazel build //cmd/farewell
Target //cmd/farewell:farewell up-to-date:
  bazel-bin/cmd/farewell/farewell_/farewell
```

The name of the directory no longer protects anything. What you write does. And since `go build` does reject it, a repository where both live side by side can build with Bazel and fail with Go.

**Correct pattern.** For a package `x/internal/y`, `visibility = ["//x:__subpackages__"]`: the package `x` and everything below it, which is what Go allows.

The values of `visibility`:

| Who can depend on it | Value |
|---|---|
| Only its own `BUILD.bazel` (what happens if you write nothing) | — |
| One specific package | `//greetings:__pkg__` |
| A package and whatever hangs below it | `//greetings:__subpackages__` |
| Anyone | `//visibility:public` |

Measured: without `visibility` on `//greetings`, `bazel build //cmd/greet` gives `Visibility error: target '//greetings:greetings' is not visible from target '//cmd/greet:greet_lib'`. And with `//greetings:__pkg__` on `format`, the exercise builds, because only `greetings` imports it.

## 4. The binary is a package too

`cmd/farewell` uses the shape from module 1: the files in the `go_binary`. `cmd/greet` uses the other one:

```starlark
go_library(
    name = "greet_lib",
    srcs = ["main.go"],
    importpath = "example.com/course/cmd/greet",
    visibility = ["//visibility:private"],
    deps = ["//greetings"],
)

go_binary(
    name = "greet",
    embed = [":greet_lib"],
    visibility = ["//visibility:public"],
)
```

The code of the `main` package goes in a private `go_library`, and the `go_binary` has no files: with `embed`, it embeds that package and links it.

```
$ bazel run //cmd/greet -- gopher es
Hola, Gopher.
$ bazel run //cmd/farewell -- gopher
See you later, Gopher.
```

For whoever uses it, nothing changes. It is the shape Gazelle documents for its generated `BUILD` files; I could not check it here, because Gazelle 0.55.0 and 2.0.0-beta.3 did not build with Go 1.27.3. That is left for module 3.

A measured detail: with `embed`, touching `main.go` runs two `GoCompilePkg` (`greet_lib` and `greet`), 0.04 s each.

## 5. What gets recompiled?

Which actions `bazel build //...` runs depending on what you change (from the execution log):

| Change | Actions | Time |
|---|---|---|
| Nothing | — | 0.10 s |
| The body of `Phrase`, in `format` | `GoCompilePkg` of `format`; `GoLink` of the two binaries | 0.50 s |
| A string in `greetings/languages.go` | `GoCompilePkg` of `greetings`, `farewell`, `greet_lib` and `greet`; `GoLink` of the two binaries | 0.57 s |
| A blank line in `cmd/greet/main.go` | `GoCompilePkg` of `greet_lib` and `greet` | 0.13 s |

In the second case, `greetings` is not recompiled even though it imports `format`: what `format` exports did not change. In the third, the packages that import `greetings` are recompiled. I did not investigate why that change alters what is exported and the other does not.

With the Go tools, `go build -v ./...` (which does not link when there are several `main` packages) lists the packages it compiles: after the change in `format`, `format` and `greetings`; after the change in `languages.go`, `greetings` and the two programs.

**From clean.**

```
$ bazel clean && bazel build //...
INFO: Elapsed time: 27.695s, Critical Path: 25.83s
INFO: 23 processes: 14 internal, 9 darwin-sandbox.
```

Of those 28 s, 14.2 s are the `rules_go` tool and 10.1 s the standard library: the same ones as in module 1. Your five compiles add up to 0.2 s. On your machine you pay for that once. In continuous integration, every clean machine pays for it again on every run. Module 5 comes back to this number.

## 6. Quick guide: from Go to Bazel

| Idea | With Go | With Bazel |
|---|---|---|
| A package | a directory | `go_library` |
| Its name | module from `go.mod` + path | `importpath` |
| Its dependencies | `go list -deps ./cmd/greet` | `bazel query "deps(//cmd/greet)"` |
| Who uses it | — | `bazel query "rdeps(//..., //greetings)"` |
| Protecting it | `internal/` directory | `visibility` |

## 7. What you take away, and what comes next

- Every Go package is a `go_library`, with the import path it already had.
- In `deps` goes only what your code imports.
- `internal` is written as `visibility`, and Bazel obeys what is written, not the name of the directory.
- Changing a package recompiles just enough; building from clean pays again for the tool and the standard library.

Module 3 introduces Gazelle, which writes all these `BUILD.bazel` files from your code.

How `rules_go` gets Bazel to compile a language it knows nothing about, and how Bazel works inside (what an action is, why an identical result cuts the recompilation short, how visibility is evaluated) is in the "Bazel Uncovered" series, on the same channel.

## 8. Questions

1. You add the package `greetings/internal/languages`. How many new `BUILD.bazel` files do you need, what `importpath` does it carry and where does each part come from?
2. `cmd/farewell` does not declare `//greetings/internal/format` in `deps`, and the binary contains it. Why is it not needed? When would it be?
3. You are going to change the signature of `format.Phrase`. Which command tells you which targets to review, and what does each argument mean?
4. A colleague puts `//visibility:public` on an `internal` package "so that it builds". What protection is lost, who would notice and what value should they have used?
5. You remove `visibility` from `//greetings`. What message do you expect, and at what point of the build does it appear?
6. You change a string inside `format.Phrase` and run `bazel build //...`. With the table in section 5, which actions run and which one does not? What does `go build -v ./...` show for the same change?
7. Your pipeline starts in a clean container. Of the 28 s in section 5, how many are your code? What is repeated on every run?

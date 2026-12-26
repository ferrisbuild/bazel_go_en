# Module 1: From go build to bazel build

This module is for someone who already works with `go mod`, `go build`, `go run`, `go test` and `gopls`, and wants to take an existing project to Bazel. It does not explain how Bazel works inside: it explains what changes in your day to day.

All the evidence was run on 2026-12-25 with Bazel 9.3.1, `rules_go` 0.63.0 and Go 1.27.3 on macOS 26 arm64, on the workspace in `exercise/`, with no Go installed on the machine and with `--disk_cache=` so that no disk cache hides what is measured. The `go` commands were run with the Go that Bazel downloaded, on a copy of the exercise without the `BUILD.bazel` files and with a `go.mod` (`module example.com/course`). The timings belong to that machine: trust the proportions. Nothing was measured on Linux, with remote execution, or on a machine without Xcode.

## 0. Your Go project today

The exercise is an ordinary Go project: three programs in `cmd/` and one package, `greetings`, that one of them imports.

```
$ find . -name '*.go' | sort
./cmd/formal/main.go
./cmd/greet/greet.go
./cmd/greet/main.go
./cmd/where/main.go
./greetings/greetings.go
```

That code is not moved or rewritten. Bazel is added on top.

The Go tools do four things for you without being asked:

```
$ go list -f '{{.ImportPath}}: {{.GoFiles}}' ./...          # discovers the files in each directory
example.com/course/cmd/formal: [main.go]
example.com/course/cmd/greet: [greet.go main.go]
example.com/course/cmd/where: [main.go]
example.com/course/greetings: [greetings.go]
$ go list -f '{{.Imports}}' ./cmd/formal                    # reads the imports and, with go.mod, builds the graph
[example.com/course/greetings fmt]
$ go env GOVERSION GOCACHE                                  # uses the machine's Go and cache
go1.27.3
/Users/…/Library/Caches/go-build
$ go build ./cmd/greet && ls                                # leaves the binary next to the code
cmd     go.mod  greet   greetings
```

Bazel makes those pieces explicit:

| What Go inferred | With Bazel |
|---|---|
| Which files make up the package | `srcs`, in `BUILD.bazel` |
| Which packages it depends on | `deps`, in `BUILD.bazel` |
| Which Go version compiles it | `go_sdk`, in `MODULE.bazel` |

In a real project you do not write them: Gazelle generates and maintains them (module 3). The deal is explicit in exchange for three things: the same compiler across the team, incremental compilation you can trust, and reproducible binaries.

## 1. Adding Bazel without breaking your workflow

```
$ find . -name '*.go' -o -name '*.bazel' | sort
./MODULE.bazel
./cmd/formal/BUILD.bazel
./cmd/formal/main.go
./cmd/greet/BUILD.bazel
./cmd/greet/greet.go
./cmd/greet/main.go
./cmd/where/BUILD.bazel
./cmd/where/main.go
./greetings/BUILD.bazel
./greetings/greetings.go
```

A `MODULE.bazel` at the root and a `BUILD.bazel` in every directory with Go code. The `.go` files are the same.

`MODULE.bazel`:

```starlark
module(name = "bazel_with_go")

bazel_dep(name = "rules_go", version = "0.63.0")

go_sdk = use_extension("@rules_go//go:extensions.bzl", "go_sdk")
go_sdk.download(version = "1.27.3")
```

- `bazel_dep` brings in `rules_go`: the rules that know how to compile Go.
- `go_sdk.download` pins the Go version. Bazel downloads it: it is the same for the whole team, whatever each person has installed.

`cmd/greet/BUILD.bazel`:

```starlark
load("@rules_go//go:def.bzl", "go_binary")

go_binary(
    name = "greet",
    srcs = [
        "greet.go",
        "main.go",
    ],
)
```

**Two questions every Go programmer has.**

- *Am I going to list files and dependencies by hand?* No. In a real project, Gazelle generates and maintains the `BUILD.bazel` files by reading your Go code (module 3). Here they are written by hand once, to understand what it generates.
- *Do I have to delete `go.mod`?* No. In a real repository it stays: your editor and `gopls` keep using it. The exercise does not have one for a single reason: to show that Bazel compiles with no Go installed on the machine.

The equivalence is direct:

```
$ go run ./cmd/greet Gopher
Hello, Gopher.
$ bazel run //cmd/greet -- Gopher
INFO: Running command line: bazel-bin/cmd/greet/greet_/greet <args omitted>
Hello, Gopher.
```

`//cmd/greet` is a label: the package `cmd/greet` (the directory that has a `BUILD.bazel`) and, inside it, the target `greet`. Written in full it is `//cmd/greet:greet`; when the target is named after the directory, it can be omitted.

What comes before `--` is for Bazel; what comes after, for your program:

```
$ bazel run //cmd/greet --help-me
ERROR: --help-me :: Unrecognized option: --help-me
$ bazel run //cmd/greet -- --help-me
Hello, --help-me.
```

An argument that does not start with a dash (`bazel run //cmd/greet Gopher`) also reaches the program without `--`; always writing them avoids the surprise.

And the machine where this was measured has no Go installed:

```
$ go version
zsh: command not found: go
$ bazel build //cmd/greet
INFO: Build completed successfully, 1 total action
```

## 2. Your daily workflow

The first build, with everything already downloaded:

```
$ bazel build //cmd/greet
INFO: Elapsed time: 29.787s, Critical Path: 27.85s
INFO: 14 processes: 10 internal, 4 darwin-sandbox.
```

Of the 14 processes, 10 are Bazel's internal work that launches no program. The other four, according to the execution log:

| Action | What it does | Time |
|---|---|---|
| `GoToolchainBinaryBuild` | compiles the tool that `rules_go` builds with | 15.1 s |
| `GoStdlib` | compiles the Go standard library | 11.1 s |
| `GoCompilePkg` | compiles your package | 0.04 s |
| `GoLink` | links the binary | 0.34 s |

Almost none of that time is your code, and it is paid only once. Your day to day is this:

```
$ bazel build //cmd/greet            # no changes
INFO: Elapsed time: 0.167s, Critical Path: 0.00s
INFO: 1 process: 1 internal.
$ bazel build //cmd/greet            # after editing cmd/greet/greet.go
INFO: Elapsed time: 0.534s, Critical Path: 0.41s
INFO: 4 processes: 2 internal, 2 darwin-sandbox.
```

Editing a file runs two actions: `GoCompilePkg` for that package and `GoLink`.

A second cold build on the same machine took 26.1 s: these numbers move by a few seconds from run to run. The very first time, including the downloads of `rules_go` and the SDK, depends on the network.

## 3. Where does the binary end up?

With `go build` it ended up next to the code. With Bazel:

```
$ bazel build //cmd/greet
Target //cmd/greet:greet up-to-date:
  bazel-bin/cmd/greet/greet_/greet
$ bazel-bin/cmd/greet/greet_/greet Gopher
Hello, Gopher.
```

It ends up in `bazel-bin/`, inside a directory named after the target plus an underscore. `bazel-bin` is a symbolic link to Bazel's output.

**The `bazel run` trap.** It builds and runs, but not in your directory. `cmd/where/main.go` prints where it is:

```
$ cd cmd && bazel run //cmd/where
os.Getwd(): <output_base>/execroot/_main/bazel-out/darwin_arm64-fastbuild/bin/cmd/where/where_/where.runfiles/_main
userDir(): …/exercise/cmd
```

The working directory is a tree inside Bazel's output. A program that opens `config.yaml` with a relative path will not find it there.

**Correct pattern.** `bazel run` leaves the directory you launched the command from in `BUILD_WORKING_DIRECTORY` (and the workspace root in `BUILD_WORKSPACE_DIRECTORY`). The user's relative paths are resolved against that variable when it exists, and against `os.Getwd()` when it does not:

```go
func userDir() string {
	if dir := os.Getenv("BUILD_WORKING_DIRECTORY"); dir != "" {
		return dir
	}
	dir, _ := os.Getwd()
	return dir
}
```

```
$ cd cmd && ../bazel-bin/cmd/where/where_/where      # launched directly
os.Getwd(): …/exercise/cmd
userDir(): …/exercise/cmd
```

## 4. Files and internal packages

**The files.** `go build` discovered the ones in the directory. Bazel compiles the ones in `srcs`. If you remove `"greet.go"` from the list:

```
$ bazel build //cmd/greet
ERROR: cmd/greet/BUILD.bazel:3:10: GoCompilePkg cmd/greet/greet.a failed: (Exit 1): builder failed: …
cmd/greet/main.go:13:14: undefined: greet
```

The file is still on disk, but the compiler does not receive it. It will happen to you when you create a new file: you have to add it, or let Gazelle do it.

**The packages.** `cmd/formal/main.go` imports a package from the same repository:

```go
import (
	"fmt"

	"example.com/course/greetings"
)
```

On the Bazel side, that import is connected in three places that have to match:

| File | What it says |
|---|---|
| `cmd/formal/main.go` | `import "example.com/course/greetings"` |
| `greetings/BUILD.bazel` | `importpath = "example.com/course/greetings"` |
| `cmd/formal/BUILD.bazel` | `deps = ["//greetings"]` |

```starlark
go_library(
    name = "greetings",
    srcs = ["greetings.go"],
    importpath = "example.com/course/greetings",
    visibility = ["//visibility:public"],
)
```

```starlark
go_binary(
    name = "formal",
    srcs = ["main.go"],
    deps = ["//greetings"],
)
```

- `importpath` carries exactly the text of the `import`.
- `visibility` says which other Bazel packages may depend on the library. By default, none outside its own.
- `deps` carries the library's label.

If you remove `deps`:

```
$ bazel build //cmd/formal
compilepkg: missing strict dependencies:
	…/cmd/formal/main.go: import of "example.com/course/greetings"
No dependencies were provided.
Check that imports in Go sources match importpath attributes in deps.
```

"Strict" means that every target declares what its code imports directly; it is not enough for the package to arrive through another dependency.

Two variants of the failure, measured while preparing the exercise:

| What is missing | What Bazel says |
|---|---|
| `importpath` on the library, with `deps` in place | the same `missing strict dependencies … No dependencies were provided`: the message misleads, the dependency is there |
| `visibility` on the library | `Visibility error: target '//greetings:greetings' is not visible from target '//cmd/formal:formal'`, before compiling anything |

In a real project, Gazelle writes these lines from your imports.

## 5. What changes in the binary

The Bazel binary is not identical to the one from `go build`. Three differences.

**It is reproducible.**

```
$ shasum -a 256 bazel-bin/cmd/greet/greet_/greet
e20c8cbe75910bfa34aa7f42c660d56f4adb5533297a3e09bddbf9ac0d239dba
$ bazel clean && bazel build //cmd/greet
$ shasum -a 256 bazel-bin/cmd/greet/greet_/greet
e20c8cbe75910bfa34aa7f42c660d56f4adb5533297a3e09bddbf9ac0d239dba
```

Measured on the same machine and in the same directory. I did not measure it across machines.

**Stack traces carry no paths from your disk.**

```
$ go build -o where_go ./cmd/where && ./where_go panic
main.main()
	/Users/…/copy_go/cmd/where/main.go:21 +0x120
$ bazel-bin/cmd/where/where_/where panic
main.main()
	cmd/where/main.go:21 +0x120
```

**It carries less metadata.**

```
$ go version -m where_go
where_go: go1.27.3
	path	example.com/course/cmd/where
	mod	example.com/course	(devel)
	build	-buildmode=exe
	build	-compiler=gc
	build	CGO_ENABLED=1
	…
$ go version -m bazel-bin/cmd/where/where_/where
bazel-bin/cmd/where/where_/where: go1.27.3
	path	cmd/where
```

If your program uses `runtime/debug.ReadBuildInfo` to show its version, it will not find the module or the options in the Bazel binary. The alternative is called stamping and has its place in a later module.

## 6. cgo and pure binaries

Just like `go build` (note `CGO_ENABLED=1` in the output of `go version -m`), `rules_go` leaves cgo on by default. The binary is linked with the machine's C compiler, against system libraries:

```
$ otool -L bazel-bin/cmd/greet/greet_/greet
	/usr/lib/libresolv.9.dylib
	/usr/lib/libSystem.B.dylib
	/System/Library/Frameworks/Foundation.framework/Versions/C/Foundation
	/usr/lib/libobjc.A.dylib
```

With the Go tools you would turn cgo off with `CGO_ENABLED=0`. In Bazel, the equivalent is `pure = "on"` on the `go_binary`:

```
$ bazel build //cmd/greet:greet_pure
INFO: Elapsed time: 8.686s, Critical Path: 8.40s
INFO: 13 processes: 10 internal, 3 darwin-sandbox.
$ otool -L bazel-bin/cmd/greet/greet_pure_/greet_pure
	/usr/lib/libSystem.B.dylib
	/usr/lib/libresolv.9.dylib
```

The cost: the standard library is compiled again, in its pure version. Only once.

A side effect: `greet_pure` is built in a different configuration, and after building it the `bazel-bin` link points to another directory. `bazel-bin/cmd/greet/greet_/greet` stops existing at that path until you build `//cmd/greet` again. The stable path comes from `bazel cquery //cmd/greet --output=files`.

**Which one to use.** If your code or your dependencies call C, you need cgo. If it is pure Go, `pure = "on"`: the binary stops depending on the machine's C compiler, and it is the basis of cross-compilation (module 9).

## 7. Quick guide: from Go to Bazel

| Task | With Go | With Bazel |
|---|---|---|
| Build everything | `go build ./...` | `bazel build //...` |
| Run with arguments | `go run ./cmd/greet Gopher` | `bazel run //cmd/greet -- Gopher` |
| List packages or targets | `go list ./...` | `bazel query //...` |
| Locate the binary | `go build -o greet` | `bazel cquery --output=files //cmd/greet` |
| Turn cgo off | `CGO_ENABLED=0` | `pure = "on"` |

Two more, for measuring: the `INFO: N processes` line of the build says what really ran, and `--execution_log_json_file=f.json` with `jq -r '[.mnemonic, .metrics.totalTime] | @tsv' f.json` says how long each action took.

## 8. What you take with you, and what comes next

- Your Go code did not change: Bazel was added on top.
- What Go resolved silently is now written down, and in a real project Gazelle maintains it.
- The first build pays for the tool and the standard library once; after that, half a second.
- The binary is reproducible.

Module 2 splits a project into packages: `go_library`, `importpath` and visibility.

This course teaches how to use `rules_go`. How Bazel works inside (what an action is, why a different configuration doubles the work, what the runfiles tree is) is in the "Bazel Uncovered" series, on the same channel.

## 9. Questions

1. You add `cmd/greet/farewell.go` with a new function and call it from `main.go`. `go build` works and `bazel build //cmd/greet` fails. What message do you expect, from which action, and which line of which file do you change?
2. The first build took 30 s and the second under two tenths of a second. A colleague concludes that "Bazel compiles Go very slowly". With the table in section 2, what do you answer, and what would you measure to know how long their package really takes?
3. A program reads `config.yaml` from the current directory. It works when launched from `bazel-bin` and fails with `bazel run`. Explain why with section 3 and give two different fixes.
4. `main.go` imports `example.com/course/greetings`, `deps` has `//greetings`, and Bazel says `missing strict dependencies … No dependencies were provided`. What do you look at first?
5. Your pipeline signs the binary and compares the hash between two CI runs. With `go build` it never matched. Which two properties from section 5 explain it, and what do you lose in exchange?
6. You want a minimal container image, with no C libraries. Which attribute do you change, which action runs again, and why does `bazel-bin` stop showing the other binary?
7. Your team uses `gopls`. When you add Bazel, what do you do with `go.mod`, and who maintains the `BUILD.bazel` files when someone adds an import?

# Module 4: External Dependencies

The project now imports a third-party module. This module explains how Bazel reads your `go.mod`, what you can import and what you cannot, which version really gets compiled, and whether it pays to keep `go.mod` or delete it.

All the evidence was run on 2026-12-27 with Bazel 9.3.1, `rules_go` 0.66.0, Gazelle 0.55.0 and Go 1.27.3 on macOS 26 arm64, on the `exercise/` workspace and with `--disk_cache=`. The `go` commands were run with the Go SDK that Bazel downloads (`bazel run @rules_go//go -- …`), because the measuring machine has no Go installed; here they are written the way someone who has it types them. The times are from that machine; what matters is the proportion.

## 0. Your dependencies today

```
$ go get rsc.io/quote@v1.5.2
go: added golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c
go: added rsc.io/quote v1.5.2
go: added rsc.io/sampler v1.3.0
```

`go.mod` keeps the module you asked for and the ones that came with it, marked `// indirect`:

```
require (
	golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c // indirect
	rsc.io/quote v1.5.2
	rsc.io/sampler v1.3.0 // indirect
)
```

In `cmd/greet/main.go` it is one import and one call:

```go
import "rsc.io/quote"
...
fmt.Println(quote.Go())
```

```
$ go run ./cmd/greet Gopher
Hello, Gopher.
Don't communicate by sharing memory, share memory by communicating.
```

## 1. Declaring them in Bazel

Gazelle reads the import and writes a dependency, but Bazel does not know where that module comes from:

```
$ bazel run //:gazelle
$ bazel build //...
ERROR: … No repository visible as '@io_rsc_quote' from main repository
```

You tell it in `MODULE.bazel`:

```starlark
go_deps = use_extension("@gazelle//:extensions.bzl", "go_deps")
go_deps.from_file(go_mod = "//:go.mod")
use_repo(go_deps, "io_rsc_quote")
```

- `go_deps` is a Gazelle extension. `from_file` hands it your `go.mod`: the modules and their versions come from there, and the sums from `go.sum`. In module 2 Bazel was not reading `go.mod` yet; now it does.
- `use_repo` makes a repository visible to your code. You do not write it:

```
$ bazel mod tidy
INFO: Updated use_repo calls for @gazelle//:extensions.bzl%go_deps
```

The name of the repository is the module path reversed and with underscores: `rsc.io/quote` → `io_rsc_quote`; `golang.org/x/text` → `org_golang_x_text`.

With the extension declared, Gazelle writes the right label:

```starlark
deps = [
    "//greetings",
    "@io_rsc_quote//:quote",
],
```

```
$ bazel run //cmd/greet -- Gopher
Hello, Gopher.
Don't communicate by sharing memory, share memory by communicating.
```

A measured detail: if you run Gazelle **before** declaring `go_deps`, it writes `@io_rsc_quote//:go_default_library`, the old name. After declaring it and running Gazelle again, it corrects it to `@io_rsc_quote//:quote`.

## 2. What is indirect cannot be used undeclared

Import `rsc.io/sampler`, which you did not ask for: it came with `quote`.

```
$ go build ./...
$ echo $?
0
```

Go compiles. Bazel does not:

```
$ bazel run //:gazelle
$ bazel build //...
ERROR: … No repository visible as '@io_rsc_sampler' from main repository
```

The repository exists in the build (`quote` uses it), but your code only sees the ones `use_repo` names, and `bazel mod tidy` only puts the direct dependencies of `go.mod` there. The fix is two commands:

```
$ go mod tidy          # sampler becomes a direct dependency in go.mod
$ bazel mod tidy       # use_repo(go_deps, "io_rsc_quote", "io_rsc_sampler")
$ bazel run //cmd/greet -- Gopher
Hello, Gopher.
Don't communicate by sharing memory, share memory by communicating.
Hello, world.
```

If you run `go` through `bazel run @rules_go//go --`, `go mod tidy` runs `bazel mod tidy` for you (`rules_go: Running 'bazel mod tidy' since go.mod changed...`).

It is the same visibility rule from module 2, applied to third-party modules: what you use, you declare.

## 3. A single version for the whole build

```
$ go list -m all
example.com/course
golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c
rsc.io/quote v1.5.2
rsc.io/sampler v1.3.0

$ bazel mod show_repo @@gazelle++go_deps+org_golang_x_text
  importpath = "golang.org/x/text",
  version = "v0.44.0",
```

Go compiles `x/text` from 2017; Bazel, v0.44.0. The reason: `rules_go` 0.66.0 also needs `golang.org/x/text` (its `go.mod` asks for v0.44.0), and `go_deps` resolves a single version of each module for the whole build, the highest one. With `go_deps.from_file` no warning came out.

The consequence: the same program, built with `go build` and with Bazel, can carry different versions of an indirect module. If that matters to you for a specific module, make it direct and ask for the version yourself.

## 4. Keep `go.mod` or delete it?

Some teams delete `go.mod` and leave Bazel as the only source. It can be done, and this is how it looks:

`go.MODULE.bazel`:

```starlark
go_deps = use_extension("@gazelle//:extensions.bzl", "go_deps")
go_deps.module(
    path = "rsc.io/quote",
    sum = "h1:w5fcysjrx7yqtD/aO+QwRjYZOKnaM9Uh2b40tElTs3Y=",
    version = "v1.5.2",
)
go_deps.module(
    path = "rsc.io/sampler",
    sum = "h1:7uVkIFmeBqHfdjD+gZwtXXI+RODJ2Wc4O7MPEh/QiW4=",
    version = "v1.3.0",
)
go_deps.module(
    path = "golang.org/x/text",
    sum = "h1:qgOY6WgZOaTkIIMiVjBQcw93ERBE4m30iBm00nkL0i8=",
    version = "v0.0.0-20170915032832-14c0d48ead0c",
)
use_repo(go_deps, "io_rsc_quote", "io_rsc_sampler", "org_golang_x_text")
```

`MODULE.bazel`:

```starlark
include("//:go.MODULE.bazel")
```

Root `BUILD.bazel`:

```starlark
# gazelle:prefix example.com/course
gazelle(name = "gazelle")
```

Three measured things:

- **Every module, the indirect ones too.** With only `quote` declared: `No sum for rsc.io/sampler@v1.3.0 found`.
- **`include`.** `MODULE.bazel` can include other files of the same repository. It keeps it from growing without end: one fragment per topic (the Go modules, the images, the tools). It works just the same if you keep `go.mod`.
- **The Go tools are left with no module.**

```
$ go build ./...
pattern ./...: directory prefix . does not contain main module or its selected dependencies
```

In this variant Gazelle does warn about the version from section 3: `Version conflict found for Go module golang.org/x/text: requested with go_deps.module: v0.0.0-20170915032832-14c0d48ead0c, selected by Go: v0.44.0`.

| | With `go.mod` | Without `go.mod` |
|---|---|---|
| Versions | `go get`, `go mod tidy` | by hand: path, version and sum |
| Indirect ones | Go computes them | one entry per module |
| `go build`, `go vet` | they work | no main module |
| Gazelle's prefix | read from `go.mod` | `# gazelle:prefix` |
| What to maintain | `go.mod` and `use_repo` (with `bazel mod tidy`) | only `go.MODULE.bazel` |
| Ways to build | `go` and Bazel | only Bazel: `go build` fails |

**When to pick each.** Keep `go.mod` if someone on the team uses the Go tools or their editor on the repository, or if the module is published for others to import. Delete it if Bazel is the only way to build and you want a single list: without `go.mod`, whoever tries to use `go` (a person or an AI agent programming in the repository) gets an error, and only Bazel is left. In this course, `go.mod` stays.

The editor was not measured in either variant.

## 5. Your daily workflow

**With `go.mod`**, adding a dependency is three commands:

```
$ go get rsc.io/quote@v1.5.2
$ bazel mod tidy
$ bazel run //:gazelle
```

**Without `go.mod`**, `go get` no longer works, and you have to ask for the sum separately:

```
$ go get rsc.io/quote@v1.5.2
go: go.mod file not found in current directory or any parent directory.

$ go mod download -json rsc.io/quote@v1.5.2
	"Sum": "h1:w5fcysjrx7yqtD/aO+QwRjYZOKnaM9Uh2b40tElTs3Y=",
```

With that sum you write the `go_deps.module` entry in `go.MODULE.bazel`. Declaring only the module you import is not enough:

```
$ bazel build //...
Error in fail: No sum for rsc.io/sampler@v1.3.0 found, update go.sum with:
```

There is no `go.mod` to tidy here: you have to repeat `go mod download -json` and add one entry per indirect module (`rsc.io/sampler`, `golang.org/x/text`). When they are all there:

```
$ bazel mod tidy && bazel run //:gazelle
```

```
$ bazel build //...
INFO: Elapsed time: 0.138s, Critical Path: 0.00s

$ bazel clean && bazel build //...
INFO: Elapsed time: 33.226s, Critical Path: 31.22s
INFO: 139 processes: 45 internal, 94 darwin-sandbox.
```

With no changes, fourteen hundredths of a second. From clean, 33 s and 139 processes: on top of the `rules_go` tooling and the standard library come your dependencies and Gazelle (`//...` includes `//:gazelle`). It is what every clean continuous integration machine pays, on every run. The solution is the subject of module 5.

## 6. Quick guide: from Go to Bazel

| Idea | With Go | With Bazel |
|---|---|---|
| Adding a module | `go get` | `go get` + `bazel mod tidy` + `bazel run //:gazelle` |
| Where they are declared | `go.mod` | `go_deps.from_file(go_mod = "//:go.mod")` |
| Importing | `import "rsc.io/quote"` | `@io_rsc_quote//:quote` (Gazelle writes it) |
| Using an indirect one | it compiles | `go mod tidy` + `bazel mod tidy` |
| Version of an indirect one | the one in `go.mod` | the highest one in the whole build |

## 7. What you take with you, and what comes next

- Your dependencies stay in `go.mod`; Bazel reads them with two lines and `bazel mod tidy` maintains the third.
- You can only import what you declared as direct.
- There is a single version of each module in the whole build, and it may not be the one in your `go.mod`.
- `include` splits `MODULE.bazel` into fragments.

Module 5 brings tests and the cache your whole team shares.

How a module extension creates those repositories is in the "Bazel Uncovered" series, on the same channel.

## 8. Questions

1. Your `go.mod` has `github.com/google/uuid`. What repository name does it get, and which command adds it to `use_repo`?
2. You run Gazelle and `bazel build //...` says `No repository visible as '@…'`. What two different causes did you see in this module, and how is each one fixed?
3. `go build ./...` compiles an import of an `// indirect` module and Bazel does not. What rule does Bazel apply, and what does your team gain from it?
4. `go list -m all` and `bazel mod show_repo` give different versions of `golang.org/x/text`. Why, and which one goes into the binary Bazel builds?
5. A teammate proposes deleting `go.mod`. Give two reasons for and two against, with what was measured.
6. What is `include` in `MODULE.bazel` for? Propose how you would split the one of a monorepo with Go, images and tools.
7. Of the clean-build time, which part is your code? What repeats on every continuous integration run?

..............................................................................

## root.go

`var GitTag string`
`var GitCommit string`

- GitTag → stores the Git tag of the current build (like v1.2.0)
- GitCommit → stores the Git commit hash of the code (like a1b2c3d4)
- Usually set at build time using Go’s -ldflags -X.
- Purpose: your binary knows what version it is for logging or debugging.

`rootCmd = &cobra.Command{ ... }`
`Use:   "ticketing",`
`Short: "REST API for booking cinema tickets",`

Base CLI command for our app. Built using cobra, which makes it easy to run
subcommands and flags (like `--config`).

`&cobra.Command{…}` = pointer to a new cobra.Command struct. Using a pointer allows us
to modify it later (add flags, subcommands, etc.) and makes code efficient by avoiding
copying large structs

`func init() { ... }`
Runs automatically before main.

Sets up:

- Configuration loading (initConfig)
- Logger (initLogger)
- CLI flag for config file

`Logger = log.NewLogfmtLogger(...)...`
Creates a structured logger.

- Prints a log on startup including:
- Git tag
- Git commit
- Example log:

To get log info run
`go build -ldflags "-X 'cmd.GitTag=v1.2.0' -X 'cmd.GitCommit=c3d4e5f6'" -o ticketing`

You should see something like
ts=2026-02-28T13:57:42.840263Z caller=root.go:45 msg=starting git_tag=v1.2.0
git_commit=c3d4e5f6
REST API for booking cinema tickets

..............................................................................

## group.go

`import sync`
Sync is a standard Go package that provides basic synchronization primitives f
or goroutines. It’s used to coordinate multiple goroutines so they don’t step on
each other or to wait for them to finish.

Common things in sync:

- sync.Mutex → locks for safe shared data access
- sync.WaitGroup → wait for a group of goroutines to finish
- sync.Once → run something exactly once

`type Group struct { fn []func(<-chan struct{}) error`

- The Group struct has one field called `fn`.
- fn is a `slice` (like a dynamic array) of functions.

- Each function in the slice takes a single argument: `<-chan struct{}` - a read-only
  channel used for stop signals. The type returns an error: error.

---

`func (g *Group) Add(fn func(<-chan struct{}) error) {..`

- `(g *Group)` -> receiver. This means `Add` is a method on the Group struct.
- `g` is a pointer to the Group we’re calling it on.

- Using a pointer `*Group` allows the method to modify the original struct, not
  a copy.

- `fn func(<-chan struct{}) error`
  This is the parameter of Add. `fn` must be a function that takes a read-only
  channel - `<-chan struct{}` as input (used to signal stop), and returns an
  error. So Add expects a `task function` that can run concurrently.

- `g.fn = append(g.fn, fn)`
  We take the resulting slice from append and assign it back to g.fn. This
  ensures `g.fn` actually contains the new function.

///////////////////////////////////////////////////////////////////////////////

Channels syntax

Read-only channel (you can only receive from it)
`var stop <-chan struct{}`

Send-only channel (you can only send to it)
`var sig chan<- struct{}`

Normal channel (can send and receive)
`var ch chan struct{}`

//////////////////////////////////////////////////////////////////////////////

`func (g *Group) Run() error {...`

`if len(g.fn) < 1 {...`

- `g.fn` is the list of tasks we added with Add.
- If there are no tasks, there’s nothing to do, so return nil (no error).

`var wg sync.WaitGroup`
`wg.Add(len(g.fn))`

- `wg = wait group`, a Go tool to wait for multiple goroutines to finish.
- `wg.Add(len(g.fn))` says “I have this many tasks to wait for.”

`stop := make(chan struct{})`
`result := make(chan error, len(g.fn))`

- `stop` = a signal channel to tell tasks to stop (we’ll come back to this).
- `result` = a channel to collect errors from each task. The buffer size = number
  of tasks so nothing blocks.

`for _, fn := range g.fn {...`
For each task in g.fn:

- Start it in a new goroutine (Go’s version of a thread).
- defer wg.Done() says “when this task finishes, tell the wait group I’m done.”
- Run the task with fn(stop) and send any returned error into result.

`range` = "go through each item in a list, array, slice, map, or string." It gives
us the position and the value for each item. `_` = ignore the position if we
don’t need it.

`go func(fn func(<-chan struct{}) error) {...`

- Preceding with `go` keyword means run this function concurrently in a goroutine
- start a new concurrent task (goroutine).
- The anonymous function takes fn as input and runs it immediately.

`defer wg.Wait()`
`defer close(stop)`

- defer wg.Wait() = wait for all tasks to finish before exiting Run.
- defer close(stop) = when Run ends, signal tasks to stop if they are still running.

Defer means “do this at the end of the function, just before returning.”

`return <-result`

- Wait for one task to send an error into result and return it.
- If a task succeeded, it will send nil, which is fine.

Basically, Run() runs all tasks, waits for them to finish, and returns the first
error it sees.

............................................................................

[NOTE] FOLDER NAMES EXPLAINED

`cmd` — the entry point layer. Contains the CLI commands that start the
application. Convention in Go projects for "things that produce a binary".

`internal` — code that is private to this module. Go enforces this — no
other module can import anything from internal/. Used for packages that
support the app but aren't meant to be a public library.

`workgroup` — named after what it does: manages a group of goroutines
that work together and need to stop together.

# Go Crash Course: the example programs

Every program in *Go Crash Course [Study Notes]* is here, one folder per program. The PDF itself is a
download on the [course's releases page](https://github.com/Kudakwashemaro/go-for-enterprise-software/releases/latest).
Units 0–9 of the course cite its pages and point at these folders.

This folder is its own Go module, `gocrash`, so run the commands below from inside it.

## Run one program

```
cd crash-course
go run ./examples/01-first/hello
```

- Arguments go after the path: `go run ./examples/01-first/args alpha beta`.
- For typed input, run the program, type, then press Ctrl+D to end the input.
- To build an executable instead: `go build ./examples/01-first/hello`.

## Check everything

```
cd crash-course
go build ./...     # compiles every program
go vet ./...       # finds likely mistakes
```

Folders whose names start with `_` (like `examples/01-first/_unused-variable`) hold programs that are
meant to fail to compile or to fail `go vet`. `./...` skips them. Run `go build` inside one to see the
error the PDF shows.

## What is where

| Path | What |
|------|------|
| `examples/NN-topic/PROGRAM/main.go` | The examples, one folder per section of the PDF |
| `go.mod` | Makes this folder one module, `gocrash` |

The worked solutions to the crash course's eight exercises are not published. The course's
practice pages set the same exercises, and Claude marks them when you save.

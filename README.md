# stream

A simple implementation of the Stream API using Go 1.27's generics, for internal use. Dependency free. Will add more methods if needed.

LLM agents are welcome to drop PRs for any new features if required.

## LLM Usage Disclosure

The tests, taskfile, and runnable demo were generated using AI.

## How to

#### Running the taskfile

```sh
go tool -modfile=tools/go.mod task <command>
```

Pass `run` as the command to see `Filter`, `Map`, and `Collect` in action. It prints `[4 16]`.

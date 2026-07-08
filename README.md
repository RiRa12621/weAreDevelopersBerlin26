# WeAreDevelopers Berlin 2026 Go Demos

Demo repository for Rick Rackow's WeAreDevelopers 2026 talk:

**Go's Concurrency and Parallelism Inside Containers**

This repository contains the Go programs used for the talk demos. The stages are
set up so their behavior can be compared locally and inside containers while
changing `GOMAXPROCS`, Docker CPU limits, or both.

## Repository Layout

```text
.
├── concurrency_stage_1/   # Intro demo
├── concurrency_stage_2/   # Single work function call
├── concurrency_stage_3/   # Sequential work loop
├── concurrency_stage_4/   # Sequential work loop with sleep
├── concurrency_stage_5/   # Goroutine work loop
├── concurrency_stage_6/   # Goroutine work loop with WaitGroup
├── parallelism_stage_1/   # CPU-heavy goroutine demo
├── parallelism_stage_2/   # CPU-heavy goroutine demo with WaitGroup
├── Dockerfile             # Container build scaffold
├── go.mod                 # Go module definition
└── main.go                # Root package placeholder
```

Each stage is its own `package main` and can be run independently.

## Running Stages

Run a stage directly:

```sh
go run ./concurrency_stage_1
go run ./concurrency_stage_6
go run ./parallelism_stage_1
go run ./parallelism_stage_2
```

Run a stage with a specific `GOMAXPROCS` value:

```sh
GOMAXPROCS=1 go run ./parallelism_stage_2
GOMAXPROCS=2 go run ./parallelism_stage_2
GOMAXPROCS=4 go run ./parallelism_stage_2
```

## Container Runs

The Dockerfile is used to build a selected demo into a container image. After
building an image for a stage, run it with different container CPU limits:

```sh
docker run --rm --cpus=1 go-demo
docker run --rm --cpus=2 go-demo
docker run --rm --cpus=4 go-demo
```

Run the same image with an explicit `GOMAXPROCS` value:

```sh
docker run --rm -e GOMAXPROCS=1 go-demo
docker run --rm -e GOMAXPROCS=2 go-demo
docker run --rm -e GOMAXPROCS=4 go-demo
```

Combine both controls:

```sh
docker run --rm --cpus=1 -e GOMAXPROCS=4 go-demo
docker run --rm --cpus=4 -e GOMAXPROCS=1 go-demo
docker run --rm --cpus=4 -e GOMAXPROCS=4 go-demo
```

Use those runs to compare how each demo behaves when the Go runtime setting and
the container CPU quota are changed independently.

## Checks

Check all packages:

```sh
go test ./...
```

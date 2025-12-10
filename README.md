# lem-in

## Overview

lem-in is a Go implementation of an ant colony pathfinding algorithm. The program finds multiple non-overlapping paths from a start room to an end room in a graph, and efficiently schedules ants to traverse these paths in the minimum number of turns.

## Project Structure

```
.
├── cmd/
│   └── main.go              # Entry point
├── internal/
│   ├── graph/
│   │   └── graph.go         # Graph data structure
│   ├── parse/
│   │   └── parser.go        # Input parsing
│   ├── pretty/
│   │   └── pretty.go        # Output formatting
│   └── sim/
│       └── sim.go           # Simulation logic
└── path/
    └── paths.go             # Pathfinding algorithms
```

## Features

- Parse graph definitions from input
- Find optimal paths through the graph
- Simulate ant movement and collision handling
- Pretty-print results

## Usage

```bash
go run cmd/main.go input.txt
```

## Building

```bash
go build -o lem-in ./cmd
```

## Example

```bash
./lem-in test00.txt
```
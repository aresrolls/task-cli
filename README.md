# Task CLI

A simple and elegant task manager for your terminal.

## Installation

### Using go install (recommended)

```
go install github.com/yourusername/task-cli/cmd/task@latest
```

Make sure `$GOPATH/bin` (usually `~/go/bin`) is in your PATH.

### Manual installation

```
git clone https://github.com/yourusername/task-cli.git
cd task-cli
./build.sh
./install.sh
```

## Usage

```
# Add a task
task add "Complete Go project"

# List all tasks
task list

# Complete a task by ID
task do 1

# Complete a task by description
task do "Complete Go project"

# Interactive mode
task interactive
```

## Features

- ✓ Simple, intuitive interface
- ✓ Persistent storage with BoltDB
- ✓ Interactive mode for easy task management
- ✓ Complete tasks by ID or description
- ✓ Beautiful output with timestamps

## Development

```
# Run tests
go test ./...

# Build
go build -o task ./cmd/task

# Run
./task --help
```

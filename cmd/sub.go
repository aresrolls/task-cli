/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/aresrolls/task-cli/pkg/task"
	"github.com/spf13/cobra"
)

// subCmd represents the sub command
var subCmd = &cobra.Command{
	Use:   "sub [parent id] [task description]",
	Short: "Make a subtask",
	Long: `Create a subtask for an existing task. The first argument is the parent task's display ID (e.g. 8 or 8.1).

Example:
  task sub 8 "Write unit tests"
  task sub 8.1 "Fix edge case"
`,
	Args: cobra.MinimumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		parentDisp := args[0]
		desc := args[1]
		if len(args) > 2 {
			desc = strings.Join(args[1:], " ")
		}

		tasks, err := database.GetAllTasks()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading tasks: %v\n", err)
			os.Exit(1)
		}

		parentID, err := resolveDisplayID(parentDisp, tasks)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Invalid parent ID %q: %v\n", parentDisp, err)
			os.Exit(1)
		}

		newTask, err := database.AddSubTask(parentID, desc)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error adding subtask: %v\n", err)
			os.Exit(1)
		}

		// include the new task for display ID computation
		tasks = append(tasks, newTask)
		display := formatDisplayID(newTask, tasks)
		fmt.Printf("Subtask added with ID %s: %s\n", display, newTask.Desc)
	},
}

// resolveDisplayID turns a display id like "8", "8.1", "8.1.1" into the internal task ID
func resolveDisplayID(disp string, tasks []*task.Task) (int, error) {
	parts := strings.Split(disp, ".")
	if len(parts) == 0 {
		return 0, fmt.Errorf("empty id")
	}

	// find top-level by integer ID
	rootID, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, fmt.Errorf("invalid root id: %w", err)
	}

	// map tasks by ID for fast lookup
	byID := make(map[int]*task.Task)
	for _, t := range tasks {
		byID[t.ID] = t
	}

	current, ok := byID[rootID]
	if !ok {
		return 0, fmt.Errorf("task with ID %d not found", rootID)
	}

	// traverse deeper parts, interpreting each as 1-based index among siblings
	for i := 1; i < len(parts); i++ {
		idx, err := strconv.Atoi(parts[i])
		if err != nil || idx < 1 {
			return 0, fmt.Errorf("invalid segment %q", parts[i])
		}

		children := childrenOf(current.ID, tasks)
		if idx > len(children) {
			return 0, fmt.Errorf("child index %d out of range (have %d children)", idx, len(children))
		}

		current = children[idx-1]
	}

	return current.ID, nil
}

// childrenOf returns tasks whose Parent equals parentID, sorted by ID ascending
func childrenOf(parentID int, tasks []*task.Task) []*task.Task {
	var out []*task.Task
	for _, t := range tasks {
		if t.Parent == parentID {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// formatDisplayID returns a display id for task like "8", "8.1", "8.1.1"
func formatDisplayID(t *task.Task, tasks []*task.Task) string {
	// map tasks by ID
	byID := make(map[int]*task.Task)
	for _, tt := range tasks {
		byID[tt.ID] = tt
	}

	// build parts from bottom to top
	var parts []string
	curr := t
	for curr.Parent != 0 {
		siblings := childrenOf(curr.Parent, tasks)
		// find index of curr among siblings
		idx := 0
		for i, s := range siblings {
			if s.ID == curr.ID {
				idx = i + 1 // 1-based
				break
			}
		}
		parts = append([]string{strconv.Itoa(idx)}, parts...)
		curr = byID[curr.Parent]
		if curr == nil {
			break
		}
	}

	// top-level is the root's internal ID
	parts = append([]string{strconv.Itoa(curr.ID)}, parts...)
	return strings.Join(parts, ".")
}

func init() {
	rootCmd.AddCommand(subCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// subCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// subCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

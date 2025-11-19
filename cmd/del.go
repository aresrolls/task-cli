/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/aresrolls/task-cli/pkg/task"

	"github.com/spf13/cobra"
)

// parseIDRange parses arguments in the format "start:end" or single number
// Returns start and end IDs (inclusive). For single numbers, end will equal start.
func parseIDRange(arg string) (start, end int, err error) {
	parts := strings.Split(arg, ":")
	switch len(parts) {
	case 1:
		// Single number
		start, err = strconv.Atoi(parts[0])
		if err != nil {
			return 0, 0, fmt.Errorf("invalid ID format: %s", arg)
		}
		return start, start, nil
	case 2:
		// Range format start:end
		start, err = strconv.Atoi(parts[0])
		if err != nil {
			return 0, 0, fmt.Errorf("invalid start ID in range: %s", parts[0])
		}
		end, err = strconv.Atoi(parts[1])
		if err != nil {
			return 0, 0, fmt.Errorf("invalid end ID in range: %s", parts[1])
		}
		// Swap if end is less than start
		if end < start {
			start, end = end, start
		}
		return start, end, nil
	default:
		return 0, 0, fmt.Errorf("invalid range format: %s (use 'ID' or 'start:end')", arg)
	}
}

// delCmd represents the del command
var delCmd = &cobra.Command{
	Use:   "del ID|RANGE [ID|RANGE...]",
	Short: "Delete a task or range of tasks permanently",
	Long: `Delete will permanently remove tasks from the database.
You can provide task IDs individually or as ranges:

Examples:
  task del 1          # Delete task 1
  task del 2:5        # Delete tasks 2 through 5
  task del 1 3:5 7    # Delete task 1, tasks 3-5, and task 7`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		// Load all tasks once for resolving display IDs and sibling indices
		tasks, err := database.GetAllTasks()
		if err != nil {
			fmt.Printf("Error retrieving tasks: %v\n", err)
			os.Exit(1)
		}

		// map by ID for quick lookup
		byID := make(map[int]*task.Task)
		for _, t := range tasks {
			byID[t.ID] = t
		}

		for _, arg := range args {
			ids, err := resolveArgToIDList(arg, tasks)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				os.Exit(1)
			}

			for _, id := range ids {
				// capture display representation before deletion
				display := strconv.Itoa(id)
				if t, ok := byID[id]; ok {
					display = formatDisplayID(t, tasks)
				}

				if err := database.DeleteTask(id); err != nil {
					fmt.Printf("Error deleting task with ID %s: %v\n", display, err)
					continue
				}
				fmt.Printf("Task with ID %s deleted.\n", display)
			}
		}
	},
}

// resolveArgToIDList accepts an argument which may be:
// - a single numeric ID (e.g., "3")
// - a numeric range (e.g., "2:5")
// - a single hierarchical display ID (e.g., "8.1")
// - a hierarchical sibling range (e.g., "8.1:8.3")
// It returns the list of internal task IDs that should be deleted for that arg.
func resolveArgToIDList(arg string, tasks []*task.Task) ([]int, error) {
	// helper map
	byID := make(map[int]*task.Task)
	for _, t := range tasks {
		byID[t.ID] = t
	}

	if strings.Contains(arg, ":") {
		parts := strings.SplitN(arg, ":", 2)
		left := parts[0]
		right := parts[1]

		leftIsHier := strings.Contains(left, ".")
		rightIsHier := strings.Contains(right, ".")

		// Both numeric (preserve previous behavior)
		if !leftIsHier && !rightIsHier {
			start, end, err := parseIDRange(arg)
			if err != nil {
				return nil, err
			}
			var ids []int
			for id := start; id <= end; id++ {
				ids = append(ids, id)
			}
			return ids, nil
		}

		// Resolve both sides to internal IDs
		var leftID, rightID int
		var err error
		if leftIsHier {
			leftID, err = resolveDisplayID(left, tasks)
			if err != nil {
				return nil, err
			}
		} else {
			leftID, err = strconv.Atoi(left)
			if err != nil {
				return nil, fmt.Errorf("invalid ID: %s", left)
			}
		}

		if rightIsHier {
			rightID, err = resolveDisplayID(right, tasks)
			if err != nil {
				return nil, err
			}
		} else {
			rightID, err = strconv.Atoi(right)
			if err != nil {
				return nil, fmt.Errorf("invalid ID: %s", right)
			}
		}

		// If both sides were hierarchical and share the same parent, interpret as sibling index range
		if leftIsHier && rightIsHier {
			leftTask := byID[leftID]
			rightTask := byID[rightID]
			if leftTask == nil || rightTask == nil {
				return nil, fmt.Errorf("one of the tasks in range not found")
			}

			if leftTask.Parent == rightTask.Parent {
				siblings := childrenOf(leftTask.Parent, tasks)
				// find indices
				var lidx, ridx int = -1, -1
				for i, s := range siblings {
					if s.ID == leftTask.ID {
						lidx = i
					}
					if s.ID == rightTask.ID {
						ridx = i
					}
				}
				if lidx == -1 || ridx == -1 {
					return nil, fmt.Errorf("failed to locate siblings for range")
				}
				if lidx > ridx {
					lidx, ridx = ridx, lidx
				}
				var ids []int
				for i := lidx; i <= ridx; i++ {
					ids = append(ids, siblings[i].ID)
				}
				return ids, nil
			}
			// different parents: fall through to numeric-range between internal IDs
		}

		// Fallback: delete numeric inclusive range between leftID and rightID
		if leftID > rightID {
			leftID, rightID = rightID, leftID
		}
		var ids []int
		for id := leftID; id <= rightID; id++ {
			ids = append(ids, id)
		}
		return ids, nil
	}

	// Single token
	if strings.Contains(arg, ".") {
		id, err := resolveDisplayID(arg, tasks)
		if err != nil {
			return nil, err
		}
		return []int{id}, nil
	}

	// plain numeric
	id, err := strconv.Atoi(arg)
	if err != nil {
		return nil, fmt.Errorf("invalid ID format: %s", arg)
	}
	return []int{id}, nil
}

func init() {
	rootCmd.AddCommand(delCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// delCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// delCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

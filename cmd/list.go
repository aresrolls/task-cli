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
	"time"

	"github.com/aresrolls/task-cli/pkg/task"
	"github.com/spf13/cobra"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",
	Long: `Displays all tasks with their status.
You can see which tasks are completed and which are pending.

Example:
  task list
`,
	// Set up a --all flag to show all tasks including completed ones
	// Args: cobra.NoArgs, --- IGNORE ---
	Run: func(cmd *cobra.Command, args []string) {

		tasks, err := database.GetAllTasks()
		if err != nil {
			fmt.Printf("Error retrieving tasks: %v\n", err)
			os.Exit(1)
		}
		if len(tasks) == 0 {
			fmt.Println("No tasks found.")
			return
		}

		// Build children map from all tasks (so indices are stable even when hiding completed tasks)
		byID := make(map[int]*task.Task)
		children := make(map[int][]*task.Task)
		for _, t := range tasks {
			byID[t.ID] = t
			children[t.Parent] = append(children[t.Parent], t)
		}

		// sort children slices by ID so sibling indices are deterministic
		for _, slice := range children {
			sort.Slice(slice, func(i, j int) bool { return slice[i].ID < slice[j].ID })
		}

		// Find top-level tasks (Parent == 0) and sort by ID
		roots := children[0]
		sort.Slice(roots, func(i, j int) bool { return roots[i].ID < roots[j].ID })

		fmt.Println("ID\tDescription")
		fmt.Println("--\t-----------")

		// Recursive print function. indexParts holds the sequence of sibling indices for non-root nodes.
		var printNode func(t *task.Task, rootID int, indexParts []int, depth int)
		printNode = func(t *task.Task, rootID int, indexParts []int, depth int) {
			// Determine whether to show this task
			if listAll || !t.Compl {
				// compute display id
				var display string
				if len(indexParts) == 0 {
					display = strconv.Itoa(rootID)
				} else {
					parts := make([]string, 0, 1+len(indexParts))
					parts = append(parts, strconv.Itoa(rootID))
					for _, p := range indexParts {
						parts = append(parts, strconv.Itoa(p))
					}
					display = strings.Join(parts, ".")
				}

				status := "[ ]"
				if t.Compl {
					status = "[✓]"
				}

				timeAgo := formatTimeAgo(t.CrAt)

				indent := strings.Repeat("  ", depth)
				fmt.Printf("%s%s\t%s %s (added %s)\n", indent, display, status, t.Desc, timeAgo)
			}

			// print children
			kids := children[t.ID]
			for i, c := range kids {
				// sibling index is 1-based
				idx := i + 1
				newParts := append(append([]int(nil), indexParts...), idx)
				printNode(c, rootID, newParts, depth+1)
			}
		}

		// Walk roots
		for _, r := range roots {
			printNode(r, r.ID, nil, 0)
		}
	},
}

var listAll bool

func formatTimeAgo(t time.Time) string {
	duration := time.Since(t)

	switch {
	case duration < time.Minute:
		return "just now"
	case duration < time.Hour:
		minutes := int(duration.Minutes())
		return fmt.Sprintf("%d minute(s) ago", minutes)
	case duration < 24*time.Hour:
		hours := int(duration.Hours())
		return fmt.Sprintf("%d hour(s) ago", hours)
	default:
		days := int(duration.Hours() / 24)
		return fmt.Sprintf("%d day(s) ago", days)
	}
}

func init() {
	rootCmd.AddCommand(listCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// listCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly. Add --all (-a) to include completed tasks.
	listCmd.Flags().BoolVarP(&listAll, "all", "a", false, "Show all tasks including completed ones")
}

/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// doCmd represents the do command
var doCmd = &cobra.Command{
	Use:   "do [task ID or description]",
	Short: "Mark task as completed",
	Long: `Mark a task as completed by providing its ID or description.

Example:
  task do 1
  task do Buy groceries
`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		identifier := args[0]

		// Try to parse as ID
		if id, err := parseID(identifier); err == nil {
			err := database.CompleteTask(id)
			if err != nil {
				fmt.Printf("Error marking task as completed: %v\n", err)
				os.Exit(1)
			}
		} else {
			// Otherwise treat as description
			desc := identifier
			if len(args) > 1 {
				for _, arg := range args[1:] {
					desc += " " + arg
				}
			}
			err := database.CompleteTaskByDesc(desc)
			if err != nil {
				fmt.Printf("Error marking task as completed: %v\n", err)
				os.Exit(1)
			}
		}
		if _, err := parseID(identifier); err == nil {
			fmt.Printf("Task with ID %s marked as completed.\n", identifier)
		} else {
			// Otherwise treat as description
			desc := identifier
			if len(args) > 1 {
				for _, arg := range args[1:] {
					desc += " " + arg
				}
			}
			fmt.Printf("Task \"%s\" marked as completed.\n", desc)
		}
	},
}

func init() {
	rootCmd.AddCommand(doCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// doCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// doCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

// parseID tries to parse a string as an internal DB task ID
func parseID(s string) (int, error) {
	tasks, err := database.GetAllTasks()
	if err != nil {
		return 0, fmt.Errorf("error while parsing ID: %s", err)
	}

	id, err := resolveDisplayID(s, tasks)
	if err != nil {
		return 0, fmt.Errorf("invalid task ID: %s", s)
	}

	return id, nil
}

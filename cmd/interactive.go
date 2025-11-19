package cmd

import (
	"fmt"
	"os"
	"strconv"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
)

var interactiveCmd = &cobra.Command{
	Use:   "interactive",
	Short: "Start an interactive session to manage tasks",
	Long: `Starts an interactive session where you can add, list, and complete tasks
using a simple text-based interface.`,
	Run: func(cmd *cobra.Command, args []string) {
		runInteractiveSession()
	},
}

func runInteractiveSession() {
	for {
		var action string
		prompt := &survey.Select{
			Message: "Choose an action:",
			Options: []string{"Add Task", "List Tasks", "Complete Task", "Exit"},
		}
		survey.AskOne(prompt, &action)

		switch action {
		case "Add Task":
			var taskDesc string
			survey.AskOne(&survey.Input{Message: "Enter task description:"}, &taskDesc)
			newTask, err := database.AddTask(taskDesc)
			if err != nil {
				fmt.Printf("Error adding task: %v\n", err)
			} else {
				fmt.Printf("Task added with ID %d: %s\n", newTask.ID, newTask.Desc)
			}
		case "List Tasks":
			tasks, err := database.GetAllTasks()
			if err != nil {
				fmt.Printf("Error retrieving tasks: %v\n", err)
				continue
			}
			if len(tasks) == 0 {
				fmt.Println("No tasks found.")
				continue
			}
			fmt.Println("ID\tDescription")
			fmt.Println("--\t-----------")
			for _, t := range tasks {
				status := "[ ]"
				if t.Compl {
					status = "[✓]"
				}
				fmt.Printf("%d\t%s %s\n", t.ID, status, t.Desc)
			}
		case "Complete Task":
			var taskIDStr string
			survey.AskOne(&survey.Input{Message: "Enter task ID to complete:"}, &taskIDStr)
			taskID, err := strconv.Atoi(taskIDStr)
			if err != nil {
				fmt.Printf("Invalid task ID: %v\n", err)
				continue
			}
			err = database.CompleteTask(taskID)
			if err != nil {
				fmt.Printf("Error completing task: %v\n", err)
			} else {
				fmt.Printf("Task with ID %d marked as completed.\n", taskID)
			}
		case "Exit":
			fmt.Println("Exiting interactive session.")
			os.Exit(0)
		}
	}
}

func init() {
	rootCmd.AddCommand(interactiveCmd)
}

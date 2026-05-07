package cmd

import (
	"fmt"
	"strconv"

	"github.com/LBoorman1/go-proc-reader/process"
	"github.com/spf13/cobra"
)

var memoryCmd = &cobra.Command{
	Use:   "memory",
	Short: "Get memory usage of a process",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		pid, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Println("Invalid PID")
			return
		}

		rss, err := process.ReadMemory(pid)
		if err != nil {
			fmt.Println("Error: ", err)
			return
		}

		fmt.Printf("PID %d Memory Usage: %d KB\n", pid, rss)
	},
}

func init() {
	rootCmd.AddCommand(memoryCmd)
}

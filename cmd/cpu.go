package cmd

import (
	"fmt"
	"strconv"

	"github.com/LBoorman1/go-proc-reader/process"
	"github.com/spf13/cobra"
)

var cpuCmd = &cobra.Command{
	Use:   "cpu",
	Short: "Get CPU usage of a process",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		pid, err := strconv.Atoi(args[0])

		if err != nil {
			fmt.Println("Invalid PID")
			return
		}

		cpuUsagePercentage := process.CalculateCpuUsage(pid)

		fmt.Printf("PID: %d - CPU USAGE: %.2f%%", pid, cpuUsagePercentage)
	},
}

func init() {
	rootCmd.AddCommand(cpuCmd)
}

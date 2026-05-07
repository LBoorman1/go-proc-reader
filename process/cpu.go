package process

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func ReadProcessCpuTime(pid int) (cputime float64) {
	file, err := os.Open(fmt.Sprintf("/proc/%d/stat", pid))

	if err != nil {
		fmt.Printf("Could not open /proc/%d/stat", pid)
		return
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	if !scanner.Scan() {
		return
	}

	line := scanner.Text()

	// field 2 (comm) can contain space (systemd ) so we cannot split right away
	// must also skip ") "
	splitStartIndex := strings.LastIndex(line, ")") + 2

	lineTruncated := line[splitStartIndex:]

	fields := strings.Fields(lineTruncated)

	if len(fields) < 13 {
		fmt.Printf("Malformed stat file /proc/%d/stat", pid)
		return
	}

	// utime = fields[13]
	// stime = fields[14]
	// shifted due to removing pid and comm
	utime, uErr := strconv.ParseFloat(fields[11], 64)
	stime, sErr := strconv.ParseFloat(fields[12], 64)

	if uErr != nil {
		fmt.Printf("Could not read utime of %d", pid)
		return
	}
	if sErr != nil {
		fmt.Printf("Could not read stime of %d", pid)
		return
	}

	return (utime + stime)
}

func ReadTotalCpuTime() (totalTime float64) {
	file, err := os.Open("/proc/stat")

	if err != nil {
		return
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	if !scanner.Scan() {
		return
	}

	line := scanner.Text()
	fields := strings.Split(line, " ")

	total := 0.0

	for _, field := range fields {
		value, _ := strconv.ParseFloat(field, 64)
		total += value
	}

	return total
}

func CalculateCpuUsage(pid int) (cpuUsage float64) {
	processTime1 := ReadProcessCpuTime(pid)
	totalTime1 := ReadTotalCpuTime()

	time.Sleep(time.Second)

	processTime2 := ReadProcessCpuTime(pid)
	totalTime2 := ReadTotalCpuTime()

	processDelta := processTime2 - processTime1
	totaldelta := totalTime2 - totalTime1

	cpu_percentage := 100 * processDelta / totaldelta

	return cpu_percentage
}

package process

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func ReadMemory(pid int) (rssKB int, err error) {
	file, err := os.Open(fmt.Sprintf("/proc/%d/status", pid))

	if err != nil {
		return
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "VmRSS:") {
			fmt.Sscanf(line, "VmRSS: %d kB", &rssKB)
			return
		}
	}
	return
}

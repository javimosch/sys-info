package main
import ("fmt";"os";"os/exec";"runtime";"strings")
func main() {
	cpus := runtime.NumCPU()
	host, _ := os.Hostname()
	goos := runtime.GOOS
	arch := runtime.GOARCH
	// Get uptime on Linux
	uptime := "unknown"
	if data, err := os.ReadFile("/proc/uptime"); err == nil {
		parts := strings.Fields(string(data))
		if len(parts) > 0 { uptime = parts[0] }
	}
	// Get load avg
	load := "unknown"
	if data, err := os.ReadFile("/proc/loadavg"); err == nil {
		load = strings.Fields(string(data))[0]
	}
	// Memory info
	memTotal := "unknown"
	if data, err := os.ReadFile("/proc/meminfo"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "MemTotal:") {
				memTotal = strings.TrimSpace(strings.TrimPrefix(line, "MemTotal:"))
				break
			}
		}
	}
	fmt.Printf(`{"host":"%s","os":"%s","arch":"%s","cpus":%d,"uptime_secs":%s,"load_avg":"%s","mem_total":"%s"}`, host, goos, arch, cpus, uptime, load, memTotal)
	fmt.Println()
	
	// Also try uname
	if cmd := exec.Command("uname", "-a"); cmd != nil {
		if out, err := cmd.Output(); err == nil {
			fmt.Fprintf(os.Stderr, "%s", out)
		}
	}
}

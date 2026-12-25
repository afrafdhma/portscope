package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"text/tabwriter"
	"time"
)

// PortResult menyimpan hasil pemeriksaan satu port TCP.
type PortResult struct {
	Port    int    `json:"port"`
	Open    bool   `json:"open"`
	Service string `json:"service"`
	Latency int64  `json:"latency_ms"`
}

var commonServices = map[int]string{
	21:    "ftp",
	22:    "ssh",
	23:    "telnet",
	25:    "smtp",
	53:    "dns",
	80:    "http",
	110:   "pop3",
	143:   "imap",
	443:   "https",
	3000:  "dev-http",
	3306:  "mysql",
	5432:  "postgres",
	6379:  "redis",
	8000:  "http-alt",
	8080:  "http-proxy",
	27017: "mongodb",
}

// ParsePortRange mem-parse string rentang port seperti "80", "20-25", atau "22,80,443,8000-8002".
func ParsePortRange(spec string) ([]int, error) {
	seen := make(map[int]bool)
	var ports []int

	parts := strings.Split(spec, ",")
	for _, raw := range parts {
		p := strings.TrimSpace(raw)
		if p == "" {
			continue
		}
		if strings.Contains(p, "-") {
			bounds := strings.SplitN(p, "-", 2)
			start, err1 := strconv.Atoi(strings.TrimSpace(bounds[0]))
			end, err2 := strconv.Atoi(strings.TrimSpace(bounds[1]))
			if err1 != nil || err2 != nil || start < 1 || end > 65535 || start > end {
				return nil, fmt.Errorf("rentang port tidak valid: %q", p)
			}
			for i := start; i <= end; i++ {
				if !seen[i] {
					seen[i] = true
					ports = append(ports, i)
				}
			}
		} else {
			port, err := strconv.Atoi(p)
			if err != nil || port < 1 || port > 65535 {
				return nil, fmt.Errorf("port tidak valid: %q", p)
			}
			if !seen[port] {
				seen[port] = true
				ports = append(ports, port)
			}
		}
	}
	if len(ports) == 0 {
		return nil, fmt.Errorf("daftar port kosong")
	}
	sort.Ints(ports)
	return ports, nil
}

// GuessService menebak nama layanan umum berdasarkan nomor port.
func GuessService(port int) string {
	if s, ok := commonServices[port]; ok {
		return s
	}
	return "-"
}

// ScanPorts memeriksa daftar port secara konkuren menggunakan worker pool.
func ScanPorts(host string, ports []int, timeout time.Duration, workers int) []PortResult {
	if workers < 1 {
		workers = 1
	}
	if workers > len(ports) {
		workers = len(ports)
	}

	jobs := make(chan int, len(ports))
	results := make(chan PortResult, len(ports))

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for port := range jobs {
				addr := net.JoinHostPort(host, strconv.Itoa(port))
				start := time.Now()
				conn, err := net.DialTimeout("tcp", addr, timeout)
				elapsed := time.Since(start).Milliseconds()
				open := err == nil
				if conn != nil {
					_ = conn.Close()
				}
				results <- PortResult{
					Port:    port,
					Open:    open,
					Service: GuessService(port),
					Latency: elapsed,
				}
			}
		}()
	}

	for _, p := range ports {
		jobs <- p
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	var out []PortResult
	for r := range results {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Port < out[j].Port
	})
	return out
}

// FormatTable memformat hasil scan menjadi tabel ASCII rapi.
func FormatTable(results []PortResult, openOnly bool) string {
	var b strings.Builder
	w := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "PORT\tSTATUS\tLAYANAN\tLATENSI(ms)")
	fmt.Fprintln(w, "----\t------\t-------\t-----------")
	shown := 0
	for _, r := range results {
		if openOnly && !r.Open {
			continue
		}
		status := "TUTUP"
		if r.Open {
			status = "TERBUKA"
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%d\n", r.Port, status, r.Service, r.Latency)
		shown++
	}
	_ = w.Flush()
	if shown == 0 {
		b.WriteString("(tidak ada port terbuka yang ditemukan)\n")
	}
	return b.String()
}

func main() {
	host := flag.String("host", "127.0.0.1", "Host milik sendiri yang akan diperiksa")
	portSpec := flag.String("ports", "20-1024", "Rentang port (contoh: 80,443,8000-8010)")
	timeoutMs := flag.Int("timeout", 300, "Timeout koneksi per port dalam milidetik")
	workers := flag.Int("workers", 100, "Jumlah goroutine konkuren")
	openOnly := flag.Bool("open-only", false, "Hanya tampilkan port yang terbuka")
	asJSON := flag.Bool("json", false, "Tampilkan output dalam format JSON")
	flag.Parse()

	ports, err := ParsePortRange(*portSpec)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	results := ScanPorts(*host, ports, time.Duration(*timeoutMs)*time.Millisecond, *workers)
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(results); err != nil {
			fmt.Fprintf(os.Stderr, "Error encoding JSON: %v\n", err)
			os.Exit(1)
		}
		return
	}

	fmt.Printf("Memeriksa %s (%d port, timeout %dms, workers %d)\n\n", *host, len(ports), *timeoutMs, *workers)
	fmt.Print(FormatTable(results, *openOnly))
}

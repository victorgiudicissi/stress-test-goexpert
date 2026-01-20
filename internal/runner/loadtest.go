package runner

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/spf13/cobra"
)

type Runner struct {
}

func NewLoadTestRunner() *Runner {
	return &Runner{}
}

func (r *Runner) Run(cmd *cobra.Command, args []string) error {
	urlStr, _ := cmd.Flags().GetString("url")
	totalRequests, _ := cmd.Flags().GetInt("requests")
	concurrency, _ := cmd.Flags().GetInt("concurrency")

	if urlStr == "" || totalRequests <= 0 || concurrency <= 0 {
		return errors.New("Uso: --url=<url> --requests=<n> --concurrency=<c>")
	}

	parsed, err := url.ParseRequestURI(urlStr)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("URL inválida: %s", urlStr)
	}

	if concurrency > totalRequests {
		concurrency = totalRequests
	}

	client := &http.Client{Timeout: 15 * time.Second}

	type result struct {
		status int
		err    string
	}

	jobs := make(chan int)
	results := make(chan result)

	var wg sync.WaitGroup

	// workers
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				resp, err := client.Get(urlStr)
				if err != nil {
					results <- result{status: 0, err: err.Error()}
					continue
				}
				_ = resp.Body.Close()
				results <- result{status: resp.StatusCode, err: ""}
			}
		}()
	}

	// Close results after workers finish
	go func() {
		wg.Wait()
		close(results)
	}()

	// feed jobs
	go func() {
		for i := 0; i < totalRequests; i++ {
			jobs <- i
		}
		close(jobs)
	}()

	start := time.Now()
	var totalDone int64
	statusCounts := make(map[int]int64)
	var errCount int64

	for r := range results {
		atomic.AddInt64(&totalDone, 1)
		if r.err != "" {
			atomic.AddInt64(&errCount, 1)
			continue
		}
		count := statusCounts[r.status]
		count++
		statusCounts[r.status] = count
	}

	duration := time.Since(start)

	// report
	fmt.Println("--- Relatório de Teste de Carga ---")
	fmt.Printf("Tempo total: %v\n", duration)
	fmt.Printf("Total de requests solicitados: %d\n", totalRequests)
	fmt.Printf("Total de requests completados: %d\n", totalDone)
	fmt.Printf("Requests com erro (não HTTP): %d\n", errCount)

	var okCount int64
	for code, cnt := range statusCounts {
		if code == 200 {
			okCount = cnt
			break
		}
	}
	fmt.Printf("HTTP 200: %d\n", okCount)

	fmt.Println("Distribuição por código HTTP:")
	if len(statusCounts) == 0 {
		fmt.Println("  (nenhum código HTTP retornado)")
	} else {
		for code, cnt := range statusCounts {
			fmt.Printf("  %d: %d\n", code, cnt)
		}
	}

	// non-zero exit on errors
	if errCount > 0 || statusCounts[500] > 0 {
		os.Exit(1)
	}

	_ = start
	return nil
}

package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type StatsResponse struct {
	TotalRequest int64 `json:"totalRequest"`
	BloomBlocked int64 `json:"bloomBlocked"`
	DBQuery      int64 `json:"dbQuery"`
	CacheHit     int64 `json:"cacheHit"`
}

func main() {
	baseURL := flag.String("url", "http://localhost:8888", "target base URL")
	concurrency := flag.Int("c", 200, "concurrency")
	duration := flag.Duration("d", 30*time.Second, "duration")
	mode := flag.String("mode", "hot", "hot | mixed | invalid")
	ratio := flag.Float64("ratio", 0.5, "valid request ratio for mixed mode")
	shortcode := flag.String("shortcode", "", "short code for hot mode")
	totalN := flag.Int("n", 0, "total requests (0 = unlimited, use duration)")
	validFile := flag.String("valid", "benchmark/seed/valid_urls.txt", "valid URLs file")
	invalidFile := flag.String("invalid", "benchmark/seed/invalid_urls.txt", "invalid URLs file")
	reportFile := flag.String("report", "", "write report to file")
	flag.Parse()

	validURLs := loadLines(*validFile)
	invalidURLs := loadLines(*invalidFile)
	fmt.Printf("Loaded %d valid, %d invalid URLs\n", len(validURLs), len(invalidURLs))

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	var rngMu sync.Mutex
	randIntn := func(n int) int {
		rngMu.Lock()
		defer rngMu.Unlock()
		return rng.Intn(n)
	}
	randFloat64 := func() float64 {
		rngMu.Lock()
		defer rngMu.Unlock()
		return rng.Float64()
	}
	getPath := func() string {
		switch *mode {
		case "hot":
			return "/" + *shortcode
		case "invalid":
			if len(invalidURLs) == 0 {
				return "/zzznotexist"
			}
			return "/" + invalidURLs[randIntn(len(invalidURLs))]
		case "mixed":
			if randFloat64() < *ratio {
				if len(validURLs) == 0 {
					return "/0"
				}
				return "/" + validURLs[randIntn(len(validURLs))]
			}
			if len(invalidURLs) == 0 {
				return "/zzznotexist"
			}
			return "/" + invalidURLs[randIntn(len(invalidURLs))]
		}
		return "/"
	}

	transport := &http.Transport{
		MaxIdleConns:        *concurrency * 2,
		MaxIdleConnsPerHost: *concurrency,
		IdleConnTimeout:     90 * time.Second,
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	statsBefore := fetchStats(*baseURL)

	var (
		totalReqs  int64
		errorCount int64
	)
	var latencies []time.Duration
	var latMu sync.Mutex

	stop := make(chan struct{})
	var wg sync.WaitGroup

	fmt.Printf("Starting: mode=%s c=%d d=%v n=%d\n", *mode, *concurrency, *duration, *totalN)
	startTime := time.Now()

	for i := 0; i < *concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				if *totalN > 0 && atomic.LoadInt64(&totalReqs) >= int64(*totalN) {
					return
				}

				path := getPath()
				reqStart := time.Now()
				resp, err := client.Get(*baseURL + path)
				reqLatency := time.Since(reqStart)

				atomic.AddInt64(&totalReqs, 1)
				latMu.Lock()
				latencies = append(latencies, reqLatency)
				latMu.Unlock()

				if err != nil {
					atomic.AddInt64(&errorCount, 1)
					continue
				}
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
			}
		}()
	}

	if *totalN > 0 {
		wg.Wait()
	} else {
		time.Sleep(*duration)
		close(stop)
		wg.Wait()
	}

	elapsed := time.Since(startTime)
	statsAfter := fetchStats(*baseURL)

	total := atomic.LoadInt64(&totalReqs)
	errors := atomic.LoadInt64(&errorCount)
	var qps float64
	if elapsed.Seconds() > 0 {
		qps = float64(total) / elapsed.Seconds()
	}

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })

	p50 := percentile(latencies, 50)
	p90 := percentile(latencies, 90)
	p99 := percentile(latencies, 99)
	avg := time.Duration(0)
	for _, l := range latencies {
		avg += l
	}
	if len(latencies) > 0 {
		avg = avg / time.Duration(len(latencies))
	}

	var errPct float64
	if total > 0 {
		errPct = float64(errors) / float64(total) * 100
	}

	report := fmt.Sprintf(`# 压测结果

## 配置
- 模式: %s
- 并发: %d
- 持续: %v
- 总请求数: %d

## 性能指标
- QPS: %.0f
- 平均延迟: %v
- P50: %v
- P90: %v
- P99: %v
- 错误数: %d (%.2f%%)

## Stats 计数器差值
- TotalRequest: %d
- BloomBlocked: %d
- DBQuery: %d
- CacheHit: %d

## 环境
- GOARCH: %s
- GOMAXPROCS: %d
`,
		*mode, *concurrency, *duration, total,
		qps, avg, p50, p90, p99,
		errors, errPct,
		statsAfter.TotalRequest-statsBefore.TotalRequest,
		statsAfter.BloomBlocked-statsBefore.BloomBlocked,
		statsAfter.DBQuery-statsBefore.DBQuery,
		statsAfter.CacheHit-statsBefore.CacheHit,
		runtime.GOARCH, runtime.GOMAXPROCS(0),
	)

	fmt.Println(report)

	if *reportFile != "" {
		os.WriteFile(*reportFile, []byte(report), 0644)
		fmt.Printf("Report written to %s\n", *reportFile)
	}
}

func loadLines(path string) []string {
	file, err := os.Open(path)
	if err != nil {
		fmt.Printf("Warning: cannot open %s: %v\n", path, err)
		return nil
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

func fetchStats(baseURL string) StatsResponse {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(baseURL + "/debug/stats")
	if err != nil {
		return StatsResponse{}
	}
	defer resp.Body.Close()
	var s StatsResponse
	json.NewDecoder(resp.Body).Decode(&s)
	return s
}

func percentile(sorted []time.Duration, p int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := len(sorted) * p / 100
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"sync"
	"time"
)

const (
	serverAddr       = "http://rest-server:8080"
	totalRequests    = 10000
	concurrencyLevel = 50
	dataSize         = 10240 // 10KB
	warmupRequests   = 1000
)

type BenchmarkRequest struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Timestamp int64  `json:"timestamp"`
	Data      []byte `json:"data"`
}

type BenchmarkResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Timestamp int64  `json:"timestamp"`
	Data      []byte `json:"data"`
	Success   bool   `json:"success"`
}

func generateRandomData(size int) []byte {
	data := make([]byte, size)
	rand.Read(data)
	return data
}

func calculatePercentile(latencies []time.Duration, percentile float64) time.Duration {
	if len(latencies) == 0 {
		return 0
	}
	index := int(float64(len(latencies)) * percentile / 100.0)
	if index >= len(latencies) {
		index = len(latencies) - 1
	}
	return latencies[index]
}

func makeRequest(client *http.Client, req BenchmarkRequest) error {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return err
	}

	resp, err := client.Post(serverAddr+"/benchmark", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	_, err = io.ReadAll(resp.Body)
	return err
}

func worker(client *http.Client, requestsPerWorker int, workerID int, resultsChan chan time.Duration, wg *sync.WaitGroup) {
	defer wg.Done()

	randomData := generateRandomData(dataSize)

	for i := 0; i < requestsPerWorker; i++ {
		reqStartTime := time.Now()

		req := BenchmarkRequest{
			ID:        fmt.Sprintf("rest-request-worker-%d-req-%d", workerID, i),
			Name:      fmt.Sprintf("Test Request Worker %d Req %d", workerID, i),
			Timestamp: time.Now().UnixNano(),
			Data:      randomData,
		}

		err := makeRequest(client, req)
		if err != nil {
			log.Printf("Worker %d Request %d failed: %v", workerID, i, err)
			continue
		}

		latency := time.Since(reqStartTime)
		resultsChan <- latency
	}
}

func main() {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	resultsChan := make(chan time.Duration, totalRequests)
	var wg sync.WaitGroup

	requestsPerWorker := totalRequests / concurrencyLevel

	fmt.Printf("Starting REST benchmark with %d requests using %d concurrent workers...\n", totalRequests, concurrencyLevel)
	startTime := time.Now()

	for i := 0; i < concurrencyLevel; i++ {
		wg.Add(1)
		go worker(client, requestsPerWorker, i, resultsChan, &wg)
	}

	wg.Wait()
	close(resultsChan)

	totalTime := time.Since(startTime)

	latencies := make([]time.Duration, 0, totalRequests)
	for latency := range resultsChan {
		latencies = append(latencies, latency)
	}

	successfulRequests := len(latencies)

	if successfulRequests == 0 {
		log.Fatal("No successful requests")
	}

	sort.Slice(latencies, func(i, j int) bool {
		return latencies[i] < latencies[j]
	})

	if successfulRequests > warmupRequests {
		latencies = latencies[warmupRequests:]
		successfulRequests = len(latencies)
	}

	var totalLatency time.Duration
	for _, latency := range latencies {
		totalLatency += latency
	}
	avgLatency := totalLatency / time.Duration(successfulRequests)

	p50 := calculatePercentile(latencies, 50)
	p90 := calculatePercentile(latencies, 90)
	p99 := calculatePercentile(latencies, 99)

	rps := float64(successfulRequests) / totalTime.Seconds()

	fmt.Println("\n=== REST Benchmark Results ===")
	fmt.Printf("Total requests sent: %d\n", totalRequests)
	fmt.Printf("Successful requests (post-warmup): %d\n", successfulRequests)
	fmt.Printf("Concurrency level: %d\n", concurrencyLevel)
	fmt.Printf("Warmup requests discarded: %d\n", warmupRequests)
	fmt.Printf("Total time taken: %.2f seconds\n", totalTime.Seconds())
	fmt.Printf("Requests Per Second (RPS): %.2f\n", rps)
	fmt.Printf("Average latency: %.2f ms\n", float64(avgLatency.Nanoseconds())/1e6)
	fmt.Printf("Median latency (p50): %.2f ms\n", float64(p50.Nanoseconds())/1e6)
	fmt.Printf("90th percentile latency (p90): %.2f ms\n", float64(p90.Nanoseconds())/1e6)
	fmt.Printf("99th percentile latency (p99): %.2f ms\n", float64(p99.Nanoseconds())/1e6)
}
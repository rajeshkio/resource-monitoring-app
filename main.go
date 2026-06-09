package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"sync"
	"syscall"
	"time"
)

var (
	cache   = make(map[string][]byte)
	cacheMu sync.Mutex
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func cacheHandler(w http.ResponseWriter, r *http.Request) {
	sizeKB, err := strconv.Atoi(r.URL.Query().Get("size"))
	if err != nil || sizeKB <= 0 {
		sizeKB = 64
	}
	if sizeKB > 10240 {
		sizeKB = 10240
	}

	key := fmt.Sprintf("entry-%d", time.Now().UnixNano())
	data := make([]byte, sizeKB*1024)
	for i := range data {
		data[i] = byte(i % 256)
	}

	cacheMu.Lock()
	cache[key] = data
	size := len(cache)
	cacheMu.Unlock()

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"key":        key,
		"size_kb":    sizeKB,
		"cache_keys": size,
		"heap_mb":    mem.HeapAlloc / 1024 / 1024,
	})
}

func cacheResetHandler(w http.ResponseWriter, r *http.Request) {
	cacheMu.Lock()
	cache = make(map[string][]byte)
	cacheMu.Unlock()

	runtime.GC()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "cache cleared"})
}

func workHandler(w http.ResponseWriter, r *http.Request) {
	ms, err := strconv.Atoi(r.URL.Query().Get("duration"))
	if err != nil || ms <= 0 {
		ms = 500
	}
	if ms > 10000 {
		ms = 10000
	}

	start := time.Now()
	deadline := start.Add(time.Duration(ms) * time.Millisecond)

	// CPU-bound work: compute sine/cosine in a tight loop
	result := 0.0
	iterations := 0
	for time.Now().Before(deadline) {
		result += math.Sin(float64(iterations)) * math.Cos(float64(iterations))
		iterations++
	}

	elapsed := time.Since(start)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"duration_ms": elapsed.Milliseconds(),
		"iterations":  iterations,
		"result":      result,
	})
}

func statsHandler(w http.ResponseWriter, r *http.Request) {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	cacheMu.Lock()
	cacheKeys := len(cache)
	cacheMu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"heap_alloc_mb":  mem.HeapAlloc / 1024 / 1024,
		"heap_sys_mb":    mem.HeapSys / 1024 / 1024,
		"num_goroutines": runtime.NumGoroutine(),
		"cache_keys":     cacheKeys,
		"gc_runs":        mem.NumGC,
	})
}

func syscallTestHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	const sysKeyctl uintptr = 250

	// Attempt ptrace — blocked by RuntimeDefault seccomp, allowed without it
	// PTRACE_TRACEME = 0, on self (0)
	_, _, errno := syscall.RawSyscall(sysKeyctl, 0, 0, 0)

	result := map[string]interface{}{}
	if errno == syscall.EPERM {
		result["keyctl"] = "blocked by seccomp"
		result["safe"] = true
		result["message"] = "keyctl blocked — seccomp active"
	} else if errno == syscall.EINVAL {
		result["keyctl"] = "allowed"
		result["safe"] = false
		result["message"] = "keyctl reached kernel — no seccomp protection"
	} else if errno == 0 {
		result["keyctl"] = "allowed"
		result["safe"] = false
		result["message"] = "keyctl succeeded — no seccomp protection"
	}

	json.NewEncoder(w).Encode(result)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/cache", cacheHandler)
	mux.HandleFunc("/cache/reset", cacheResetHandler)
	mux.HandleFunc("/work", workHandler)
	mux.HandleFunc("/stats", statsHandler)
	mux.HandleFunc("/syscall-test", syscallTestHandler)

	log.Printf("resource-monitoring-app starting on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}

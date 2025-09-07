package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("Hello from main! Your Go module is ready.")
	jobsCh := make(chan Job, 5)
	var wg sync.WaitGroup
	for w := 1; w <= 3; w++ {
		wg.Add(1)
		go worker(w, jobsCh, &wg)
	}
	for i := 1; i <= 20; i++ {
		start := time.Now()
		jobsCh <- Job{ID: i}
		enqueueDur := time.Since(start)
		fmt.Printf("enqueued job %d (queue: %d/%d) enqueue=%s\n", i, len(jobsCh), cap(jobsCh), enqueueDur)
	}
	close(jobsCh)
	wg.Wait()
	fmt.Println("All jobs done")
}

type Job struct {
	ID int
}

// worker consumes jobs from jobsCh and processes them
func worker(id int, jobsCh <-chan Job, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobsCh {
		time.Sleep(1 * time.Second)
		fmt.Printf("worker %d processed job %d\n", id, job.ID)
	}
}

package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

var wg sync.WaitGroup

func printNumbers() {
	defer wg.Done()
	for i := 1; i <= 5; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println("")
}
func takeJobs(n int, ch chan int) {
	for i := range ch {
		fmt.Println("Go Routine #", n, "is handling", i)

	}
	wg.Done()
}

func printWorker(ch chan bool) {

}

func main() {
	// Create a context that cancels after 5 seconds
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Channel for jobs
	jobs := make(chan int, 10) // buffered so we can add jobs without blocking

	// WaitGroup tracks when all workers finish
	var wg sync.WaitGroup

	// Start 3 workers
	numWorkers := 3
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go worker(ctx, i, jobs, &wg)
	}

	// Send jobs to the channel
	go func() {
		for i := 1; i <= 20; i++ {
			select {
			case jobs <- i:
				fmt.Printf("Sent job %d\n", i)
			case <-ctx.Done():
				fmt.Println("Stopped sending jobs")
				return
			}
			time.Sleep(300 * time.Millisecond)
		}
		close(jobs) // Close when done sending
	}()

	// Wait for all workers to finish
	wg.Wait()
	fmt.Println("All workers stopped, program exiting")
}

// worker processes jobs until context is cancelled or channel is closed
func worker(ctx context.Context, id int, jobs <-chan int, wg *sync.WaitGroup) {
	defer wg.Done() // Signal we're done when function exits

	fmt.Printf("Worker %d started\n", id)

	for {
		select {
		case job, ok := <-jobs:
			// Channel closed, no more jobs
			if !ok {
				fmt.Printf("Worker %d: channel closed, exiting\n", id)
				return
			}

			// Process the job
			fmt.Printf("Worker %d processing job %d\n", id, job)
			time.Sleep(1 * time.Second) // simulate work

		case <-ctx.Done():
			// Context cancelled, stop immediately
			fmt.Printf("Worker %d: context cancelled, exiting\n", id)
			return
		}
	}
}

# Learning go concurrency

10 simple concurrency problems and their solutions in Go.

# 1️⃣ Goroutine basics (fire & forget)
### Problem:

Start 3 goroutines that each print a message after sleeping for a different duration.

### Concepts:
- Goroutines
- Non-deterministic execution
- time.Sleep
- Key learning

> Goroutines do not block main() automatically.

```go
func main() {
	// Using anon functions here

	// Sleeps for 2 seconds
	go func() {
		time.Sleep(time.Second * 2)
		fmt.Println("Message #1")
	}()

	// Sleeps for 4 seconds
	go func() {
		time.Sleep(time.Second * 4)
		fmt.Println("Message #2")
	}()

	// Doesn't sleep
	go func() {
		fmt.Println("Message #3")
	}()

	// At the end of main, before exiting, the program sleeps for 5 seconds to make sure all the go routines finish.
	time.Sleep(5 * time.Second)
}

// Output:
// Message #3
// Message #
// Message #2
```

---
# 2️⃣ Wait for goroutines to finish (sync.WaitGroup)

### Problem
We were using `time.Sleep` in the previous part to make sure all the go routines finish executing before main exits. But a better way to do it is using `WaitGroups`. `sync.WaitGroup` solves our problem of having to wait for go routines to finish execution before exiting a function.

Task: Launch 5 goroutines that print numbers 1–5.
Ensure main() waits until all finish.

### Concepts

- **sync.WaitGroup:** We initialize a `var wg sync.WaitGroup`.
- **Add, Done, Wait:** `Add()` adds one to the counter, `Done()` decrements from the counter and `Wait()` waits for the counter to decrease to zero before it exits out of a function.

### Key learning
- Waiting ≠ sleeping.

```go
var wg sync.WaitGroup

func printNumbers() {
	for i := 1; i <= 5; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println("")
	defer wg.Done() // defer is used so that the counter is decremented only when this specific function ends. go func() calls it and defer waits for it to finish before decrementing the counter.
}
func main() {
	wg.Add(1)
	go printNumbers()

	wg.Add(1)
	go printNumbers()

	wg.Add(1)
	go printNumbers()

	wg.Add(1)
	go printNumbers()

	wg.Add(1)
	go printNumbers()

	wg.Wait()

	fmt.Println("Done printing.")
}
```
---

# 3️⃣ Unbuffered channel handshake

### Problem

One goroutine sends numbers 1–5 on a channel.
Another goroutine receives and prints them.

### Constraints

- Use an unbuffered channel
- No sleep

### Concepts

- Blocking send/receive
- Synchronization via channels

```go
func main() {

	ch := make(chan int)
	wg.Add(2)

	//sender
	go func() {
		defer wg.Done()
		for i := 1; i < 6; i++ {
			ch <- i
		}
	}()

	//receiver
	go func() {
		defer wg.Done()
		val := 0
		for range 5 {
			val = <-ch
			fmt.Print(val, " ")
		}
	}()
	wg.Wait()
}
```

---

# 4️⃣ Buffered channel as a queue

Problem
Send 10 integers into a buffered channel of size 3.
Receive and print them in another goroutine.

### Concepts
- Buffered channels
- Backpressure
- Bloocking when buffer is full

### Key learning
- Buffered channels decouple sender and receiver — but only up to capacity.

```go
func main() {
	ch := make(chan int, 3)
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 1; i < 11; i++ {
			ch <- i
		}
	}()

	go func() {
		defer wg.Done()
		for i := 1; i < 11; i++ {
			fmt.Println(<-ch)
		}
	}()
	wg.Wait()
}

```
---

# 5️⃣ Closing channels correctly

### Problem

A producer sends numbers 1–10 then closes the channel.
A consumer ranges over the channel and prints all values.

### Concepts
- close(ch)
- for range ch
- ok idiom

### Key learning
- Only the sender should close a channel.

```go
func main() {
	ch := make(chan int, 3)
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 1; i < 11; i++ {
			ch <- i
		}
		close(ch) // Sender closes channel when its done sending.
	}()
	go func() {
		defer wg.Done()
		for i := range ch { // receiver can now use it in range, "iterate over the channel until it closes"
			fmt.Println(i)
		}
	}()
	wg.Wait()
}
```

---
# 6️⃣ Fan-out (multiple workers)

### Problem
Create 3 worker goroutines that all read from the same job channel.
Send 10 jobs and have workers print which job they handled.

### Concepts

- Work distribution
- Fan-out pattern
- Goroutine pools

### Key learning
- Channels distribute work automatically.

```go
func takeJobs(n int, ch chan int) {
	for i := range ch {
		fmt.Println("Go Routine #", n, "is handling", i)

	}
	wg.Done()
}
func main() {
	ch := make(chan int, 10)
	for i := range 10 {
		ch <- i
	}
	close(ch) // closing the channel here is important because we will use range in for loop to iterate over the channel and if we dont close it workers will still try to fetch values from it.
	wg.Add(3)
	go takeJobs(1, ch)
	go takeJobs(2, ch)
	go takeJobs(3, ch)
	wg.Wait()
}
```

---
# 7️⃣ Fan-in (merge results)

### Problem
Launch multiple goroutines that compute squares of numbers.
Merge all results into a single channel and print them.

### Concepts
- Fan-in pattern
- Multiple senders
- Coordination with WaitGroup

### Key learning
- Closing a shared result channel requires coordination.

```go
func main(){
	ch := make(chan int, 10)
	for i := range 9 {
		wg.Add(1)
		go func() {
			ch <- i * i
			wg.Done()
		}()
	}

	wg.Wait() // waiting until are the go routines finish
	close(ch) // then closing the channel
	for i := range ch {
		fmt.Println(i)
	}
}
```
---

# 8️⃣ select with timeout

### Problem
Receive from a channel, but give up if no value arrives within 1 second.

### Concepts
- select
- time.After
- Avoiding deadlocks

### Key learning
- select lets you wait on many events at once.

```go
ch := make(chan int)

	select {
	case v := <-ch:
		fmt.Println("Received: ", v)
	case <-time.After(2 * time.Second): // Since the channel has no data and isn't sending anything, this statement gets triggered
		fmt.Println("Timed out while waiting for the channel")
	}
```

---

# 9️⃣ Context cancellation

### Problem
Start a worker that prints every second.
Cancel it after 3 seconds using context.WithCancel.

### Concepts
- context.Context
- ctx.Done()
- Cancellation propagation

### Key learning
- Context is a cancellation channel with extra features.

Making a worker that prints every second:
```go
func main(){
	//Context is set with a timeout of 3 seconds
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)

	// If the function finishes before the timeout
	// we dont want our context to still be counting
	// so we use defer cancel()
	defer cancel()
	ch := make(chan int)

	go func() {

		// Best practice to close the channel when it has taken the data it needs.
		defer close(ch)
		for i := range 10 {
			select {
			case ch <- i:
				time.Sleep(1 * time.Second)
			//Here we have passed the context to the receiver too, because when the program ends after 3 seconds (because of the context timeout we set), we dont want our go routine to keep sending data
			case <-ctx.Done():
				return
			}
		}
	}()
	for {
		select {
		case job := <-ch:
			fmt.Println(job)
		case <-ctx.Done():
			fmt.Println("Cancelling the job")
			return
		}
	}
}
```


---

# 🔟 Graceful worker shutdown (realistic)

### Problem

Build a worker pool that:
- Processes jobs from a channel
- Stops gracefully when context is canceled
- Does not leak goroutines

### Concepts
- Context + channels
- Worker lifecycle
- Graceful shutdown

### Key learning
- This is the backbone of a distributed task queue.

The code for this is there in the `main.go` file.

---

### ===Suggested solving order (important)===
1 → 2 → 3 → 5 → 4 → 6 → 7 → 8 → 9 → 10
(Yes, #5 before #4 — closing channels matters early.)
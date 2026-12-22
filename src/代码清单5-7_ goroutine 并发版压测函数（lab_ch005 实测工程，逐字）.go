// benchWorkers goroutine worker pool：jobs 通道派发，results 通道归约。
func benchWorkers(db *gorm.DB, workers int) (aggResult, time.Duration) {
	ref, err := runAggregation(db)
	if err != nil {
		fail("workers warmup: %v", err)
	}
	jobs := make(chan int, nRuns)
	results := make(chan aggResult, nRuns)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				r, err := runAggregation(db)
				if err != nil {
					fail("worker run: %v", err)
				}
				results <- r
			}
		}()
	}
	start := time.Now()
	for i := 0; i < nRuns; i++ {
		jobs <- i
	}
	close(jobs)
	// 归约：主 goroutine 逐个收结果比对校验和
	go func() {
		wg.Wait()
		close(results)
	}()
	sum := 0
	for r := range results {
		if r != ref {
			fail("worker checksum mismatch: %+v vs %+v", r, ref)
		}
		sum += r.receipts
	}
	_ = sum
	return ref, time.Since(start)
}
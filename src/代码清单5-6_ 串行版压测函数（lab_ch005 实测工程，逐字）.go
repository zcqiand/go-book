// benchSerial 串行：逐次执行聚合 N 次。
func benchSerial(db *gorm.DB) (aggResult, time.Duration) {
	ref, err := runAggregation(db)
	if err != nil {
		fail("serial warmup: %v", err)
	}
	start := time.Now()
	for i := 0; i < nRuns; i++ {
		r, err := runAggregation(db)
		if err != nil {
			fail("serial run %d: %v", i, err)
		}
		if r != ref {
			fail("serial run %d checksum mismatch: %+v vs %+v", i, r, ref)
		}
	}
	return ref, time.Since(start)
}
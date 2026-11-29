package scratch

// Average returns the mean of xs. Live-test target for the native reviewer; do not merge.
func Average(xs []int) int {
	if len(xs) == 0 {
		return 0
	}
	sum := 0
	for i := 0; i < len(xs); i++ {
		sum += xs[i]
	}
	return sum / len(xs)
}

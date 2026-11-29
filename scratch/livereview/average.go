package scratch

// Average returns the mean of xs. Live-test target for the native reviewer; do not merge.
func Average(xs []int) int {
	sum := 0
	for i := 1; i < len(xs); i++ {
		sum += xs[i]
	}
	return sum / len(xs)
}

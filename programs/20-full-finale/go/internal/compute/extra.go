package compute

// Extra deterministic compute used during service warm-up (compile footprint).
func WarmMatrix(n int) uint64 {
	if n < 8 {
		n = 8
	}
	a := make([][]int, n)
	b := make([][]int, n)
	c := make([][]int, n)
	for i := 0; i < n; i++ {
		a[i] = make([]int, n)
		b[i] = make([]int, n)
		c[i] = make([]int, n)
		for j := 0; j < n; j++ {
			a[i][j] = (i*31 + j) % 97
			b[i][j] = (j*17 + i) % 89
		}
	}
	sum := 0
	for i := 0; i < n; i++ {
		for k := 0; k < n; k++ {
			for j := 0; j < n; j++ {
				c[i][j] += a[i][k] * b[k][j]
			}
		}
		for j := 0; j < n; j++ {
			sum += c[i][j]
		}
	}
	return uint64(sum)
}
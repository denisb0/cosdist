package main

func CosineDistance(a, b []float32) float32 {
	if len(a) != len(b) {
		panic("wrong vector length")
	}

	var sum float32

	for i := range a {
		sum += a[i] * b[i]
	}

	return 1 - sum
}

// CosineDistanceUnrolled uses loop unrolling to process 4 elements at once
func CosineDistanceUnrolled(a, b []float32) float32 {
	if len(a) != len(b) {
		panic("wrong vector length")
	}

	var sum float32
	n := len(a)
	i := 0

	// Process 4 elements at a time
	for i+3 < n {
		sum += a[i]*b[i] + a[i+1]*b[i+1] + a[i+2]*b[i+2] + a[i+3]*b[i+3]
		i += 4
	}

	// Handle remaining elements
	for i < n {
		sum += a[i] * b[i]
		i++
	}

	return 1 - sum
}

// CosineDistanceAccumulators uses multiple accumulators to reduce dependency chains
func CosineDistanceAccumulators(a, b []float32) float32 {
	if len(a) != len(b) {
		panic("wrong vector length")
	}

	var sum1, sum2, sum3, sum4 float32
	n := len(a)
	i := 0

	// Process 4 elements at a time with separate accumulators
	for i+3 < n {
		sum1 += a[i] * b[i]
		sum2 += a[i+1] * b[i+1]
		sum3 += a[i+2] * b[i+2]
		sum4 += a[i+3] * b[i+3]
		i += 4
	}

	// Handle remaining elements
	for i < n {
		sum1 += a[i] * b[i]
		i++
	}

	return 1 - (sum1 + sum2 + sum3 + sum4)
}

// CosineDistanceNoCheck removes length check for maximum speed (unsafe)
func CosineDistanceNoCheck(a, b []float32) float32 {
	var sum float32

	for i := range a {
		sum += a[i] * b[i]
	}

	return 1 - sum
}

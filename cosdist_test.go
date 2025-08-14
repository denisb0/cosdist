package main

import (
	"math"
	"math/rand"
	"testing"
	"time"
)

func generateRandomVector(length int, rng *rand.Rand) []float32 {
	vec := make([]float32, length)
	var sum float32
	for i := 0; i < length; i++ {
		vec[i] = float32(rng.NormFloat64())
		sum += vec[i] * vec[i]
	}

	// Normalize the vector to unit length
	norm := float32(1.0 / sqrt64(float64(sum)))
	for i := 0; i < length; i++ {
		vec[i] *= norm
	}
	return vec
}

func sqrt64(x float64) float64 {
	if x == 0 {
		return 0
	}
	z := x
	for i := 0; i < 10; i++ {
		z = (z + x/z) / 2
	}
	return z
}

func TestCosineDistance(t *testing.T) {
	tests := []struct {
		name     string
		a, b     []float32
		expected float32
		tolerance float32
	}{
		{
			name:      "identical vectors",
			a:         []float32{1, 0, 0},
			b:         []float32{1, 0, 0},
			expected:  0.0, // cosine distance = 1 - cos(0) = 1 - 1 = 0
			tolerance: 1e-6,
		},
		{
			name:      "orthogonal vectors",
			a:         []float32{1, 0, 0},
			b:         []float32{0, 1, 0},
			expected:  1.0, // cosine distance = 1 - cos(90°) = 1 - 0 = 1
			tolerance: 1e-6,
		},
		{
			name:      "opposite vectors",
			a:         []float32{1, 0, 0},
			b:         []float32{-1, 0, 0},
			expected:  2.0, // cosine distance = 1 - cos(180°) = 1 - (-1) = 2
			tolerance: 1e-6,
		},
		{
			name:      "45 degree angle",
			a:         []float32{1, 0},
			b:         []float32{float32(math.Sqrt(2)/2), float32(math.Sqrt(2)/2)},
			expected:  float32(1 - math.Sqrt(2)/2), // cos(45°) = √2/2
			tolerance: 1e-6,
		},
		{
			name:      "normalized 3D vectors",
			a:         []float32{0.6, 0.8, 0},
			b:         []float32{0.8, 0.6, 0},
			expected:  float32(1 - 0.96), // dot product = 0.6*0.8 + 0.8*0.6 = 0.96
			tolerance: 1e-6,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CosineDistance(tt.a, tt.b)
			if math.Abs(float64(result-tt.expected)) > float64(tt.tolerance) {
				t.Errorf("CosineDistance(%v, %v) = %f, expected %f", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestCosineDistancePanic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic for vectors of different lengths")
		}
	}()
	
	a := []float32{1, 0}
	b := []float32{1, 0, 0}
	CosineDistance(a, b)
}

func BenchmarkCosineDistanceMultiple(b *testing.B) {
	const vectorLen = 3072
	const numVectors = 1000

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Generate N+1 random normalized vectors
	vectors := make([][]float32, numVectors+1)
	for i := range vectors {
		vectors[i] = generateRandomVector(vectorLen, rng)
	}

	firstVector := vectors[0]
	otherVectors := vectors[1:]

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		for _, vec := range otherVectors {
			_ = CosineDistance(firstVector, vec)
		}
	}
}

func BenchmarkCosineDistanceSingle(b *testing.B) {
	const vectorLen = 3072

	rng := rand.New(rand.NewSource(42)) // Fixed seed for consistent benchmarks
	vec1 := generateRandomVector(vectorLen, rng)
	vec2 := generateRandomVector(vectorLen, rng)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = CosineDistance(vec1, vec2)
	}
}

func BenchmarkCosineDistanceUnrolled(b *testing.B) {
	const vectorLen = 3072
	
	rng := rand.New(rand.NewSource(42))
	vec1 := generateRandomVector(vectorLen, rng)
	vec2 := generateRandomVector(vectorLen, rng)
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		_ = CosineDistanceUnrolled(vec1, vec2)
	}
}

func BenchmarkCosineDistanceAccumulators(b *testing.B) {
	const vectorLen = 3072
	
	rng := rand.New(rand.NewSource(42))
	vec1 := generateRandomVector(vectorLen, rng)
	vec2 := generateRandomVector(vectorLen, rng)
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		_ = CosineDistanceAccumulators(vec1, vec2)
	}
}

func BenchmarkCosineDistanceNoCheck(b *testing.B) {
	const vectorLen = 3072
	
	rng := rand.New(rand.NewSource(42))
	vec1 := generateRandomVector(vectorLen, rng)
	vec2 := generateRandomVector(vectorLen, rng)
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		_ = CosineDistanceNoCheck(vec1, vec2)
	}
}

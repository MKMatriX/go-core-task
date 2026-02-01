package main

import (
	"math/rand"
	"testing"
	"time"
)

func TestCubeChannel(t *testing.T) {
	inChan := make(chan uint8)
	outChan := make(chan float64)
	go cubeNumbers(inChan, outChan)

	tests := []struct {
		a        uint8
		expected float64
	}{
		{0, 0},
		{1, 1},
		{2, 8},
		{10, 1000},
	}

	for _, test := range tests {
		inChan <- uint8(test.a)

		// random wait or not
		if rand.Intn(100)%2 == 0 {
			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
		}

		result := <-outChan
		if result != test.expected {
			t.Errorf("sent %d, expected %f, got %f\n", test.a, test.expected, result)
		}
	}
}

package main

import (
	"testing"
)

func TestRandomFromChannel(t *testing.T) {
	randChan := make(chan int)
	for range 3 {
		go generator(randChan)
		result := <-randChan

		if !(result > 0 && result <= 100) {
			t.Errorf("looks like we result (%d) is not from 0 to 100", result)
		} else {
			t.Logf("random number %d\n", result)
		}
	}
}

package main

import (
	"fmt"
	"testing"
	"time"
)

func TestCustomWaitGroup(t *testing.T) {
	var wg CustomWaitGroup
	for i := 1; i <= 5; i++ {
		wg.Go(func() {
			worker(i)
		})
	}
	time.Sleep(2 * time.Second) // Ждем, пока все горутины завершатся
	if wg.state.Load() != 0 {
		t.Errorf("Ожидалось, что счетчик будет равен 0, но он равен %d", wg.state.Load())
	}
	fmt.Println("Все горутины завершены")
}

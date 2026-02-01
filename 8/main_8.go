package main

import (
	"fmt"
	"sync/atomic"
	"time"
)

// well workGroups work on semaphore themself so
// we can just copy their source code
// but simplify it by clearing from race and bubble

type CustomWaitGroup struct {
	state atomic.Int32 // семафор на атомарных операциях, вспоминаю магистерский курс по С на универском кластере
}

// Add добавляет значение к счетчику.
func (wg *CustomWaitGroup) Add(delta int) {
	counter := wg.state.Add(int32(delta))
	if counter < 0 {
		panic("negative counter is not supposed to happen")
	}
}

// as in source code
func (wg *CustomWaitGroup) Go(f func()) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		f()
	}()
}

// Done уменьшает счетчик на 1.
func (wg *CustomWaitGroup) Done() {
	wg.Add(-1)
}

// Wait блокирует выполнение до тех пор, пока счетчик не станет равен нулю.
func (wg *CustomWaitGroup) Wait() {
	for {
		if wg.state.Load() == 0 {
			return
		}
	}
}

// допустим код должен выполнить https://gobyexample.com/waitgroups
func worker(id int) {
	fmt.Printf("Worker %d starting\n", id)

	time.Sleep(time.Second)
	fmt.Printf("Worker %d done\n", id)
}

func main() {
	var wg CustomWaitGroup

	for i := 1; i <= 5; i++ {
		wg.Go(func() {
			worker(i)
		})
	}

	wg.Wait()

	fmt.Println("Все горутины завершены")
}

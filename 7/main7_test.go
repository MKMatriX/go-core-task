package main

import (
	"slices"
	"testing"
)

// remove удаляет первое вхождение value из slice.
func remove(slice []int, value int) ([]int, bool) {
	index := slices.Index(slice, value)
	if index != -1 {
		return slices.Delete(slice, index, index+1), true
	}
	return slice, false
}

func TestMergeChannels(t *testing.T) {
	a := asChan(0, 1, 2, 3, 4, 5, 6, 7, 8, 9)
	b := asChan(10, 11, 12, 13, 14, 15, 16, 17, 18, 19)
	c := asChan(20, 21, 22, 23, 24, 25, 26, 27, 28, 29)

	allUsedInts := make([]int, 30)
	var notFoundInts []int
	var ok bool

	for i := range 30 {
		allUsedInts[i] = i
	}

	for v := range merge(a, b, c) {
		allUsedInts, ok = remove(allUsedInts, v)
		if !ok {
			notFoundInts = append(notFoundInts, v)
		}
	}

	if !(len(allUsedInts) == 0) {
		t.Errorf("array of unreceived but expected values %v is not empty while it must", allUsedInts)
	}
	if len(notFoundInts) > 0 {
		t.Errorf("array of received but unexpected values %v is not empty while it must", notFoundInts)
	}
}

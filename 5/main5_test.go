package main

import (
	"reflect"
	"testing"
)

func TestFindIntersection(t *testing.T) {
	tests := []struct {
		a, b     []int
		expected bool
		result   []int
	}{
		{[]int{65, 3, 58, 678, 64}, []int{64, 2, 3, 43}, true, []int{64, 3}},
		{[]int{1, 2, 3}, []int{4, 5, 6}, false, []int{}},
		{[]int{}, []int{}, false, []int{}},
		{[]int{7, 8, 9}, []int{9, 7, 8}, true, []int{9, 7, 8}},
	}

	for _, test := range tests {
		result, _ := findIntersection(test.a, test.b)
		if result != test.expected {
			t.Errorf("findIntersection(%v, %v) = %t; want %t", test.a, test.b, result, test.expected)
		}

		_, intersection := findIntersection(test.a, test.b)
		if !reflect.DeepEqual(intersection, test.result) {
			t.Errorf("findIntersection(%v, %v) = %v; want %v", test.a, test.b, intersection, test.result)
		}
	}
}

package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestFindMissingElements(t *testing.T) {
	tests := []struct {
		slice1   []string
		slice2   []string
		expected []string
	}{
		{
			slice1:   []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"},
			slice2:   []string{"banana", "date", "fig"},
			expected: []string{"apple", "cherry", "43", "lead", "gno1"},
		},
		{
			slice1:   []string{"a", "b", "c"},
			slice2:   []string{"d", "e", "f"},
			expected: []string{"a", "b", "c"},
		},
		{
			slice1:   []string{},
			slice2:   []string{"a", "b", "c"},
			expected: []string{},
		},
		{
			slice1:   []string{"a", "b", "c"},
			slice2:   []string{},
			expected: []string{"a", "b", "c"},
		},
		{
			slice1:   []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"},
			slice2:   []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"},
			expected: []string{},
		},
	}

	for _, test := range tests {
		result := findMissingElements(test.slice1, test.slice2)
		bothEmpty := len(result) == 0 && len(test.expected) == 0
		bothEqual := reflect.DeepEqual(result, test.expected)
		if !(bothEqual || bothEmpty) {
			fmt.Println(len(result), ", ", len(test.expected))
			t.Errorf(
				"findMissingElements \n%v \n%v \n%v \n%v - is expected",
				test.slice1,
				test.slice2,
				result,
				test.expected)
		}
	}
}

package main

import (
	"testing"
)

// Unit тесты для StringIntMap
func TestStringIntMap(t *testing.T) {
	sm := &StringIntMap{}

	// Тестирование метода Add
	sm.Add("one", 1)
	if (*sm)["one"] != 1 {
		t.Error("Expected value 1 for key 'one', but got ", (*sm)["one"])
	}

	// Тестирование метода Remove
	sm.Remove("one")
	if _, exists := (*sm)["one"]; exists {
		t.Error("Expected key 'one' to be removed, but it still exists")
	}

	// Восстанавливаем значение для следующих тестов
	(*sm)["one"] = 1

	// Тестирование метода Copy
	copyMap := sm.Copy()
	if len(copyMap) != len(*sm) {
		t.Error("Expected copy map to have the same length as original, but got ", len(copyMap))
	}
	for k, v := range *sm {
		if copyMap[k] != v {
			t.Error("Expected value", v, "for key", k, "in copy map, but got ", copyMap[k])
		}
	}

	// Тестирование метода Exists
	if !sm.Exists("one") {
		t.Error("Expected key 'one' to exist in the map, but it does not")
	}
	if sm.Exists("two") {
		t.Error("Expected key 'two' to not exist in the map, but it does")
	}

	// Тестирование метода Get
	val, exists := sm.Get("one")
	if !exists || val != 1 {
		t.Error("Expected value 1 for key 'one', but got ", val)
	}
	_, exists = sm.Get("two")
	if exists {
		t.Error("Expected key 'two' to not exist in the map, but it does")
	}
}

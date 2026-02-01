package main

import (
	"fmt"
	"testing"
)

func TestPrintTypes(t *testing.T) {
	intDec := 42
	intOct := 052
	intHex := 0x2a
	floatVal := 2.17
	strVal := "task 1"
	boolVal := true
	var complexVal complex64 = 1 + 2i

	// проверка что не будет panic
	printTypes(intDec, intOct, intHex, floatVal, strVal, boolVal, complexVal)
}

func TestMakeAllString(t *testing.T) {
	intDec := 42
	intOct := 052
	intHex := 0x2a
	floatVal := 2.17
	strVal := "task 1"
	boolVal := true
	var complexVal complex64 = 1 + 2i

	combinedStr := makeAllString(intDec, intOct, intHex, floatVal, strVal, boolVal, complexVal)
	expected := "42, 42, 42, 2.17000, task 1, true, (1+2i)"
	if combinedStr != expected {
		t.Errorf("Expected \n'%s' but got \n'%s'\n", expected, combinedStr)
	}
}

func TestSaltyRunes(t *testing.T) {
	intDec := 42
	intOct := 052
	intHex := 0x2a
	floatVal := 2.17
	strVal := "task 1"
	boolVal := true
	var complexVal complex64 = 1 + 2i

	combinedStr := makeAllString(intDec, intOct, intHex, floatVal, strVal, boolVal, complexVal)
	fullRunes := saltyRunes(combinedStr)
	expected := "42, 42, 42, 2.17000,go-2024 task 1, true, (1+2i)"
	if string(fullRunes) != expected {
		t.Errorf("Expected \n'%s' but got \n'%s'\n", expected, string(fullRunes))
	}
}

func TestHash(t *testing.T) {
	intDec := 42
	intOct := 052
	intHex := 0x2a
	floatVal := 2.17
	strVal := "task 1"
	boolVal := true
	var complexVal complex64 = 1 + 2i

	combinedStr := makeAllString(intDec, intOct, intHex, floatVal, strVal, boolVal, complexVal)
	fullRunes := saltyRunes(combinedStr)
	fullString := string(fullRunes)
	hash := hash(fullString)
	expectedHash := "03bc8b3c0ce09bed6a10c13b3836aea8f7ac4f1c67b54ad4f801269b79d1e3e5"
	if fmt.Sprintf("%x", hash) != expectedHash {
		t.Errorf("Expected %s but got %x", expectedHash, hash)
	}
}

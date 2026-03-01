package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	res := generateRandomElements(10)
	if len(res) != 10 {
		t.Error("Expected 10 elements, got ", len(res))
	}
	res0 := generateRandomElements(0)
	if len(res0) != 0 {
		t.Error("Expected 0 elements, got ", len(res0))
	}
}

func TestMaximum(t *testing.T) {
	if res := maximum([]int{}); res != 0 {
		t.Error("Expected 0 elements, got ", res)
	}
	if res := maximum([]int{1}); res != 1 {
		t.Error("Expected 1 element, got ", res)
	}
	if res := maximum([]int{1, 2}); res != 2 {
		t.Error("Expected 2 elements, got ", res)
	}
}

func TestMaxChunks(t *testing.T) {
	data := []int{1, 50, 100, 2, 4, 8, 9, 10, 500, 3, 20, 30, 40, 55, 66, 77}
	expected := 500
	res := maxChunks(data)
	if res != expected {
		t.Error("Expected", expected, "got", res)
	}
}

// Пишите тесты в этом файле

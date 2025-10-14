package main

import "testing"

func TestLargestNumber(t *testing.T) {
	actual := getLargest(1, 2, 3)
	expected := 3
	if actual != expected {
		t.Errorf("Expected 3 as largest among but got %d", actual)
	}

}

func TestLargestNumber2(t *testing.T) {
	actual := getLargest(4, 10, 3)
	expected := 10
	if actual != expected {
		t.Errorf("Expected 3 as largest among but got %d", actual)
	}
}

package main

import (
	"fmt"
	"testing"
)

func TestIndexOf(t *testing.T) {

	tests := []struct {
		name     string
		arr      []byte
		el       byte
		expected int
	}{
		{
			name:     "It should find correct index",
			arr:      []byte{1, 2, 3, 4},
			el:       1,
			expected: 0,
		},
		{
			name:     "It should return -1 if no index found",
			arr:      []byte{1, 2, 3, 4},
			el:       5,
			expected: -1,
		},
	}

	for _, v := range tests {
		t.Run(v.name, func(t *testing.T) {
			fmt.Printf("Array %v and value %v:", v.arr, v.el)
			index := indexOf(v.arr, v.el)

			fmt.Printf("Index: %v\n", index)
			if index != int(v.expected) {
				t.Error("Wrong index")
			}
		})
	}
}

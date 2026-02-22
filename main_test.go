package main

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestMaximum(t *testing.T) {
	testCases := []struct {
		name     string
		slc      []int
		expected int
	}{
		{"null slice", []int{}, 0},
		{"one element", []int{1}, 1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			res := maximum(tc.slc)
			assert.Equal(t, tc.expected, res)
		})
	}
}

func TestGenerateElements(t *testing.T) {
	testCases := []struct {
		name        string
		size        int
		expectedSlc int
	}{
		{"small array", 10, 10},
		{"medium array", 100, 100},
		{"large array", 1000, 1000},
		{"very large array", 10000, 10000},
		{"edge case - minimum", 8, 8},
		{"edge case - below minimum", 7, 0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := generateRandomElements(tc.size)
			assert.Equal(t, tc.expectedSlc, len(result))
		})
	}
}

func TestMaxChunks(t *testing.T) {
	testCases := []struct {
		name        string
		slc         []int
		expectedSlc int
	}{
		{"null slice", []int{}, 0},
		{"one element", []int{1}, 1},
		{"length 8", []int{1, 3, 4, 15, 6, 34, 6, 5}, 34},
	}
	for _, tv := range testCases {
		t.Run(tv.name, func(t *testing.T) {
			res := maxChunks(tv.slc)
			assert.Equal(t, tv.expectedSlc, res)
		})
	}

}

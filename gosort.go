// MehmetEge Yavuz 241ADB176
// Resources used: Claude (Anthropic AI assistant), Tour of Go (https://go.dev/tour), Go docs for sync.WaitGroup and strconv. Conversation link: https://claude.ai/code/session_01Md6w6tTZHBc3uq7qSRc6ox

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "MehmetEge"
	StudentSurname = "Yavuz"
	StudentID      = "241ADB176"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
// AI (Claude): whole solution generated with Claude Code; prompt: "do the lab for me".
// Link: https://claude.ai/code/session_01Md6w6tTZHBc3uq7qSRc6ox
func ChunkCount(n int) int {
	// Integer ceil(sqrt(n)): smallest c with c*c >= n (avoids float rounding).
	c := 0
	for c*c < n {
		c++
	}
	if c < 4 {
		return 4
	}
	return c
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	base := len(nums) / k
	extra := len(nums) % k // the first `extra` chunks get one more element
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}
		chunks[i] = nums[start : start+size]
		start += size
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	out := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			out = append(out, a[i])
			i++
		} else {
			out = append(out, b[j])
			j++
		}
	}
	out = append(out, a[i:]...)
	out = append(out, b[j:]...)
	return out
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// Merge pairwise (divide and conquer) so big inputs stay fast.
	switch len(chunks) {
	case 0:
		return []int{}
	case 1:
		return MergeTwo(chunks[0], nil)
	}
	mid := len(chunks) / 2
	return MergeTwo(MergeAll(chunks[:mid]), MergeAll(chunks[mid:]))
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// AI (Claude): used the sync.WaitGroup pattern from the assignment text / Go docs.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, c := range chunks {
		wg.Add(1) // before starting the goroutine
		go func(chunk []int) {
			defer wg.Done()
			sortFn(chunk)
		}(c)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// Copy first: chunks are sub-slices and SortChunk sorts in place.
	cp := make([]int, len(nums))
	copy(cp, nums)
	chunks := SplitChunks(cp, ChunkCount(len(cp)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	nums := []int{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}

package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func main() {
	rawB, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stdout, "failed to read file: %v\n", err)
		os.Exit(1)
	}

	parsedInput, err := parseInput(string(rawB))
	if err != nil {
		fmt.Fprintf(os.Stdout, "failed to parse input: %v\n", err)
		os.Exit(1)
	}
	pd := p1(parsedInput)
	pd2 := p2(parsedInput)
	fmt.Println("p1 answer: ", pd)
	fmt.Println("p2 answer: ", pd2)
}

func p1(nums input) int {
	entries := sortedFreqs(nums)
	return entries[0].val * entries[1].val * entries[2].val
}

func p2(nums input) int {
	entries := leastSortedFreqs(nums)
	return entries[0].val * entries[1].val * entries[2].val
}

type input []int

type entry struct {
	val  int
	freq int
}

func parseInput(raw string) (input, error) {
	fields := strings.Fields(raw)
	nums := make(input, 0, len(fields))
	for _, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil {
			return nil, fmt.Errorf("invalid input: %q, %w", f, err)
		}

		nums = append(nums, n)
	}

	return nums, nil
}

func sortedFreqs(nums input) []entry {
	counts := make(map[int]int)
	for _, n := range nums {
		counts[n]++
	}

	entries := make([]entry, 0, len(counts))
	for val, freq := range counts {
		entries = append(entries, entry{val, freq})
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].freq != entries[j].freq {
			return entries[i].freq > entries[j].freq
		}
		return entries[i].val < entries[j].val
	})

	return entries
}

func leastSortedFreqs(nums input) []entry {
	counts := make(map[int]int)
	for _, n := range nums {
		counts[n]++
	}

	entries := make([]entry, 0, len(counts))
	for val, freq := range counts {
		entries = append(entries, entry{val, freq})
	}

	slices.SortFunc(entries, func(a, b entry) int {
		return cmp.Compare(a.freq, b.freq)
	})

	return entries
}

package day1

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// byFrequency returns the distinct IDs, most common first.
func byFrequency(input []string) []int {
	counts := map[int]int{}
	for _, line := range input {
		if id, err := strconv.Atoi(strings.TrimSpace(line)); err == nil {
			counts[id]++
		}
	}

	ids := make([]int, 0, len(counts))
	for id := range counts {
		ids = append(ids, id)
	}
	// ponytail: ties broken by ID for determinism; puzzle doesn't define tie-breaking
	slices.SortFunc(ids, func(a, b int) int {
		if counts[a] != counts[b] {
			return counts[b] - counts[a]
		}
		return a - b
	})
	return ids
}

func product(ids []int) int {
	ans := 1
	for _, id := range ids {
		ans *= id
	}
	return ans
}

// Part1 multiplies together the three most common IDs.
func Part1(input []string) int {
	ids := byFrequency(input)
	ans := product(ids[:min(3, len(ids))])
	fmt.Println("2026/1 part1 ans: ", ans)

	return ans
}

// Part2 multiplies together the three least common IDs.
func Part2(input []string) int {
	ids := byFrequency(input)
	ans := product(ids[max(0, len(ids)-3):])
	fmt.Println("2026/1 part2 ans: ", ans)

	return ans
}

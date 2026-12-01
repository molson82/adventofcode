package day1

import (
	"fmt"
	"slices"
	"strings"
)

// Part1 multiplies together the three most frequent IDs.
func Part1(input []string) int {
	counts := map[string]int{}
	for _, line := range input {
		if id := strings.TrimSpace(line); id != "" {
			counts[id]++
		}
	}

	ids := make([]string, 0, len(counts))
	for id := range counts {
		ids = append(ids, id)
	}
	// ponytail: ties broken by ID string for determinism; puzzle doesn't define tie-breaking
	slices.SortFunc(ids, func(a, b string) int {
		if counts[a] != counts[b] {
			return counts[b] - counts[a]
		}
		return strings.Compare(a, b)
	})

	ans := 1
	for _, id := range ids[:min(3, len(ids))] {
		var n int
		fmt.Sscan(id, &n)
		ans *= n
	}
	fmt.Println("2026/1 part1 ans: ", ans)

	return ans
}

func Part2(input []string) int {
	var ans int
	// code here...
	fmt.Println("2026/1 part2 ans: ", ans)

	return ans
}

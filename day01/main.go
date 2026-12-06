package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

func parse() map[int]int {
	cnt := make(map[int]int)
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		i, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			panic("strconv.Atoi() failed")
		}

		cnt[i]++
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		panic("scanner.Err() is not nil")
	}

	return cnt
}

func solve(cnt map[int]int) {
	ret := slices.Collect(maps.Keys(cnt))
	slices.SortFunc(ret, func(a, b int) int {
		if cnt[a] < cnt[b] {
			return 1
		}
		if cnt[a] > cnt[b] {
			return -1
		}
		return 0
	})
	fmt.Println(ret[0] * ret[1] * ret[2])
	slices.Reverse(ret)
	fmt.Println(ret[0] * ret[1] * ret[2])
}

func main() {
	cnt := parse()
	solve(cnt)
}

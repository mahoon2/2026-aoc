package main

import (
	"bufio"
	"fmt"
	"os"
)

func modulo(c rune) int {
	switch c {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	default:
		return -1
	}
}

func parse() string {
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		err := scanner.Err()
		fmt.Fprintln(os.Stderr, err)
		panic("Scan() failed")
	}
	return scanner.Text()
}

func solve(line string) int {
	pos := 0
	for _, c := range line {
		i := modulo(c)
		if i == -1 {
			panic("Invalid character")
		}

		j := pos % 6
		if i <= j {
			pos += 6 + i - j
		} else {
			pos += i - j
		}
		// fmt.Printf("%d %c %d\n", i, c, pos)
	}

	return pos
}

func solve2(line string) int {
	cnt := [6]int{0, 0, 0, 0, 0, 0}
	for _, c := range line {
		i := modulo(c)
		cnt[i] += 1
	}

	pos := 0
	for {
		found := false
		i := pos % 6
		j := (i + 1) % 6

		for range 6 {
			j -= 1
			if j < 0 {
				j += 6
			}

			if cnt[j] != 0 {
				found = true
				break
			}
		}

		if !found {
			break
		}

		if j <= i {
			pos += 6 + j - i + 6*(cnt[j]-1)
		} else {
			pos += j - i + 6*(cnt[j]-1)
		}

		cnt[j] = 0
	}

	return pos
}

func main() {
	line := parse()
	ret := solve2(line)

	fmt.Println(ret)
}

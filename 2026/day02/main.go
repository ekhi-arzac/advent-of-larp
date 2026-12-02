package main

import (
	"bufio"
	"os"
)

var distances = [6]int{6, 1, 2, 3, 4, 5}

var values = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

var order = [6]rune{'r', 'v', 'b', 'g', 'y', 'o'}

func mod(a, b int) int {
	return (a%b + b) % b
}

func dist(start rune, dest rune) int {
	start_idx := values[start]
	dest_idx := values[dest]
	dist_idx := mod(dest_idx-start_idx, 6)
	return distances[dist_idx]
}

func partOne(program string) int {
	start := 'r'
	result := 0
	for _, dest := range program {
		result += dist(start, dest)
		start = dest
	}
	return result
}

func partTwo(program string) int {
	counter := make(map[rune]int)

	for _, char := range program {
		counter[char]++
	}

	prev := 'r'
	distance := 0
	for _, dest := range order {
		value := counter[dest]
		if value == 0 {
			continue
		}
		leap := dist(prev, dest)
		distance += (value-1)*6 + leap
		prev = dest
	}

	return distance
}

func main() {
	file, _ := os.Open("input.txt")
	defer file.Close()

	scanner := bufio.NewScanner(file)

	scanner.Scan()
	input := scanner.Text()
	println(partOne(input))
	println(partTwo(input))

}

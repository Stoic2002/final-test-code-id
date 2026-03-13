package main

import (
	"fmt"
	"strings"
)

func main() {
	//output 1
	arr := []int{2, 3, 5, 7, 11, 13}
	target := 9
	target2 := 12
	result := test1(arr, target)
	fmt.Println(result)
	result2 := test1(arr, target2)
	fmt.Println(result2)

	//output 2
	word1 := "Malam"
	word2 := "leVEL"
	word3 := "kasur iNi rusaK"
	word4 := "saYur"
	fmt.Println(test2(word1))
	fmt.Println(test2(word2))
	fmt.Println(test2(word3))
	fmt.Println(test2(word4))

	//output 3
	input := "xhixhix"
	input2 := "mic"
	target3 := "x"
	target4 := "hi"
	target5 := "mic"
	result3 := test3(input, target3)
	result4 := test3(input, target4)
	result5 := test3(input2, target5)
	fmt.Println(result3)
	fmt.Println(result4)
	fmt.Println(result5)

	//output 4
	arr2 := []int{1, 2, 3, 4}
	arr3 := []int{1, 4, 8, 9}
	arr4 := []int{9, 9, 9, 9}
	result6 := test4(arr2)
	result7 := test4(arr3)
	result8 := test4(arr4)

	fmt.Println(result6)
	fmt.Println(result7)
	fmt.Println(result8)

	//output 5
	input3 := 7
	start := 1
	input4 := 7
	start2 := 5
	test5(input3, start)
	test5(input4, start2)
}

// SOAL 1
func test1(input []int, target int) []int {
	for i := 0; i < len(input); i++ {
		for j := i + 1; j < len(input); j++ {
			if input[i]+input[j] == target {
				return []int{input[i], input[j]}
			}
		}
	}
	return nil
}

// SOAL 2
func test2(input string) bool {
	word := strings.ToLower(input)
	for i := 0; i < len(word)/2; i++ {
		if word[i] != word[len(word)-1-i] {
			return false
		}
	}
	return true
}

// SOAL 3
func test3(input string, target string) int {
	count := 0
	for i := 0; i <= len(input)-len(target); i++ {
		if input[i:i+len(target)] == target {
			count++
		}
	}

	if count > 0 {
		return count
	}
	return -1
}

// SOAL 4
func test4(input []int) []int {
	result := make([]int, len(input))
	copy(result, input)

	result[len(result)-1]++

	for i := len(result) - 1; i > 0 && result[i] == 10; i-- {
		result[i] = 0
		result[i-1]++
	}

	if result[0] == 10 {
		result[0] = 0
		result = append([]int{1}, result...)
	}

	return result
}

// SOAL 5
func test5(input int, start int) {
	for i := 1; i <= input; i++ {
		for j := 1; j <= i; j++ {
			fmt.Print(i+j+start-2, " ")
		}
		fmt.Println()
	}
}

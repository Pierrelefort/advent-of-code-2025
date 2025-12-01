package main

import (
	"fmt"
	"io/ioutil"
	"strconv"
	"strings"
)

func day01_1(input string) (int, error) {
	count := 0

	starting_value := 50
	input_splited := strings.Split(input, "\n")

	curr_value := starting_value
	for i := 0; i < len(input_splited); i++ {
		curr_str := input_splited[i]

		if len(curr_str) == 0 {
			continue
		}

		rotation := curr_str[0]
		number, err := strconv.Atoi(curr_str[1:])
		if err != nil {
			return 0, err
		}

		if rotation == 'L' {
			curr_value = curr_value - number
		}
		if rotation == 'R' {
			curr_value = curr_value + number
		}

		if curr_value < 0 {
			curr_value = 100 + curr_value
		}
		curr_value = curr_value % 100

		if curr_value == 0 {
			count += 1
		}

		fmt.Println(curr_value)
	}
	return count, nil
}

func day01_2(input string) (int, error) {
	count := 0

	starting_value := 50
	input_splited := strings.Split(input, "\n")

	curr_value := starting_value

	for i := 0; i < len(input_splited); i++ {
		curr_str := input_splited[i]

		if len(curr_str) == 0 {
			continue
		}

		rotation := curr_str[0]
		number, err := strconv.Atoi(curr_str[1:])
		if err != nil {
			return 0, err
		}

		if rotation == 'L' {
			curr_value = curr_value - number

			if curr_value < 0 {
				count += (curr_value / 100) * -1
			} else {
				count += curr_value / 100
			}
			curr_value = curr_value % 100
		}
		if rotation == 'R' {
			curr_value = curr_value + number
			count += curr_value / 100
			if curr_value >= 100 {
				curr_value = curr_value % 100
			}
		}
	}
	return count, nil
}

func main() {
	input, err := ioutil.ReadFile("inputs/input_01_00.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	res, err := day01_2(string(input))

	if err != nil {
		fmt.Println(err)
		return
	}
	if res != 6 {
		fmt.Println("Result: " + strconv.Itoa(res) + ", Expected: 6")
	}

	input, err = ioutil.ReadFile("inputs/input_01_01.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	res, err = day01_2(string(input))

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Result is " + strconv.Itoa(res))
}

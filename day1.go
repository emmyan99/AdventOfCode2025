package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"strconv"
)

func readInput(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Split(bufio.ScanLines) // splits by newline
	var result []string
	for scanner.Scan() {
		result = append(result, scanner.Text()) // append the full line
	}
	return result, scanner.Err()
}

func main() {

	file, _ := os.Open("input.txt")
	defer file.Close()
	res, err := readInput(file)
	if err != nil {
		log.Fatal(err)
	}

	// Dial always starts at 50
	currNumber := 50
	maxNumber := 100
	zeroCount := 0

	for {
		if len(res) > 0 {

			var direction string = string(res[0][0]) //string() to convert byte to string

			if direction == "L" {
				var line string = res[0]
				var turns string = line[1:]
				turnsNumber, _ := strconv.Atoi(turns) // regular type conversion can not be used for string -> int, T(v) conversions work between numeric types

				//TODO: This does not work for larger numbers
				diff := currNumber - turnsNumber
				if diff < 0 {
					currNumber = maxNumber - int(math.Abs(float64(diff)))
				} else {
					currNumber = diff
				}

				if currNumber == 0 {
					zeroCount += 1
				}

				fmt.Print("currNumber is ", currNumber)
				fmt.Print("\n")

			} else { //RIGHT
				var line string = res[0]
				var turns string = line[1:]
				turnsNumber, _ := strconv.Atoi(turns)

				currNumber = (currNumber + turnsNumber) % maxNumber
				if currNumber == 0 {
					zeroCount += 1
				}

				fmt.Print(currNumber)
				fmt.Print("\n")
			}

			res = append(res[:0], res[1:]...) // removes first element of the slice, append all elements but first

		} else {
			break
		}
	}
	fmt.Print(zeroCount)
}

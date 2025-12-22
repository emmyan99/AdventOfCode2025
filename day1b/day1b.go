package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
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

	file, _ := os.Open("../input.txt")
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

				distanceToZero := currNumber

				diff := currNumber - turnsNumber
				currNumber = mod(diff, maxNumber) // custom function to ensure modulo is always non-negative when diff is negative

				if currNumber == 0 {
					zeroCount += 1

				}
				if distanceToZero != 0 {
					if turnsNumber > distanceToZero {
						zeroCount += 1
						numberOfPasses := (turnsNumber - distanceToZero) / maxNumber
						zeroCount += numberOfPasses
						fmt.Print("passed zero ", numberOfPasses+1, " times")
						fmt.Print("\n")

					}
				} else {

				}

				fmt.Print("L ", currNumber, "\n")
				fmt.Print("zero count ", zeroCount, "\n")
				fmt.Print("\n")
			} else { //RIGHT
				var line string = res[0]
				var turns string = line[1:]
				turnsNumber, _ := strconv.Atoi(turns)

				distanceToZero := (maxNumber - currNumber)

				currNumber = (currNumber + turnsNumber) % maxNumber
				if currNumber == 0 {
					zeroCount += 1
				}

				if turnsNumber > distanceToZero {
					zeroCount += 1
					numberOfPasses := (turnsNumber - distanceToZero) / maxNumber
					zeroCount += numberOfPasses
					fmt.Print("passed zero ", numberOfPasses+1, " times")
					fmt.Print("\n")
				}

				fmt.Print("R ", currNumber, "\n")
				fmt.Print("zero count ", zeroCount, "\n")
				fmt.Print("\n")

			}

			res = append(res[:0], res[1:]...) // removes first element of the slice, append all elements but first

		} else {
			break
		}
	}
	fmt.Print(zeroCount)
}

func mod(a, b int) int {
	return (a%b + b) % b
}

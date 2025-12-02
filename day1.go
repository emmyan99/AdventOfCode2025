package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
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

	//fmt.Print(res)
	for {
		if len(res) > 0 {
			fmt.Print(res[0][0])
			res = append(res[:0], res[1:]...)
			fmt.Print(res)

			// RIGHT: curr number + new number mod 99
			// LEFT: curr number - turns, 99 - diff

		} else {
			break
		}
	}

}

package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

var dayFuncs = map[int]func(input chan string, debug func(a ...any)) (int, int, error){}
var dayDelimiters = map[int]byte{}

func main() {
	if err := run(os.Args); err != nil {
		fmt.Printf("an error occurred: %s\n", err.Error())
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("expected exactly one argument: the day number")
	}

	day, err := strconv.Atoi(args[1])
	if err != nil {
		return fmt.Errorf("failed to parse day number: %w", err)
	}

	if err := execute(day, true); err != nil {
		return err
	}

	if err := execute(day, false); err != nil {
		return err
	}

	return nil
}

func execute(day int, test bool) error {
	f, ok := dayFuncs[day]
	if !ok {
		return fmt.Errorf("no function for day %d", day)
	}

	suffix := ".test"
	if !test {
		suffix = ""
	}

	r, err := os.Open(fmt.Sprintf("input/day%d%s", day, suffix))
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}

	defer r.Close()

	input := make(chan string)

	go func() {
		reader := bufio.NewReader(r)

		for {
			line, err := reader.ReadString(dayDelimiters[day])
			if err != nil {
				if err.Error() == "EOF" {
					break
				}
				log.Fatalf("error reading file: %s", err)
			}

			input <- line[:len(line)-1]
		}

		close(input)
	}()

	res1, res2, err := f(input, printer(test))
	if err != nil {
		return fmt.Errorf("failed to run day %d: %w", day, err)
	}

	if test {
		fmt.Printf("day %d test, part1: %d\n part2: %d\n", day, res1, res2)
	} else {
		fmt.Printf("day %d actual, part1: %d\n part2: %d\n", day, res1, res2)
	}

	return nil
}

func printer(test bool) func(a ...any) {
	if test {
		return func(a ...any) {
			fmt.Println(a...)
		}
	}
	return func(a ...any) {

	}
}

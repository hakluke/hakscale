package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis"
	"github.com/google/uuid"
)

func pushIt(command string, queue string, parametersString string, test bool, timeout int, verbose bool) {

	var split []string
	var filenames []string
	var placeholders []string

	// split the parameters input into a slice of placeholder:filename pairs
	parameters := strings.Split(parametersString, ",")

	// separate the placeholder from the filename and store them in two slices for processing
	for _, p := range parameters {
		split = strings.Split(p, ":")
		placeholders = append(placeholders, split[0])
		filenames = append(filenames, split[1])
	}

	// get a slice of lines for each filename
	var fileSlices [][]string
	for _, filename := range filenames {
		newFileLines, err := readLines(filename)
		if err != nil {
			log.Fatal(err)
		}
		fileSlices = append(fileSlices, newFileLines)
	}

	if err := validateCombinationInputs(fileSlices, placeholders); err != nil {
		log.Fatal(err)
	}

	var wg sync.WaitGroup

	// create a rendom queue name for sending back data
	queueID := uuid.New().String()

	// get the results back and print them
	go printResults(queueID, &wg, verbose)

	forEachCommand(fileSlices, placeholders, command, func(line string) {
		// if -test is specified, just print the commands, otherwise push them to redis
		if test {
			fmt.Println(line)
			return
		}
		// Add before LPush so a fast worker cannot finish and call Done first.
		wg.Add(1)
		// using :::_::: as a separator between the queueID, timeout and command
		if err := redisClient.LPush(queue, queueID+":::_:::"+strconv.Itoa(timeout)+":::_:::"+line).Err(); err != nil {
			log.Println("Failed to push job:", err)
			wg.Done()
		}
	})

	// wait for all results to be returned and printed before exiting
	wg.Wait()
}

func printResults(queueID string, wg *sync.WaitGroup, verbose bool) {
	for {
		result, err := redisClient.RPop(queueID).Result()

		switch {
		case err == redis.Nil: // the queue doesn't exist, there's no output to print yet
			if verbose {
				log.Println("Awaiting output:", err)
			}
			time.Sleep(1 * time.Second)
		case err != nil: // there was an actual error trying to grab the data
			log.Println("Redis error:", err)
		case result == "": // the command returned no output, don't bother printing a blank line
			wg.Done()
		default: // we got output, print it!
			fmt.Println(result)
			wg.Done()
		}
	}
}

func validateCombinationInputs(fileSlices [][]string, placeholders []string) error {
	if len(fileSlices) == 0 {
		return fmt.Errorf("no parameter files provided")
	}
	if len(fileSlices) != len(placeholders) {
		return fmt.Errorf("got %d parameter files and %d placeholders", len(fileSlices), len(placeholders))
	}
	for i, lines := range fileSlices {
		if len(lines) == 0 {
			return fmt.Errorf("parameter file for %q is empty", placeholders[i])
		}
	}
	return nil
}

// forEachCommand yields every combination of parameter values substituted into command.
// Combinations are produced iteratively and streamed one at a time. The first parameter
// file is the fastest-changing index, and each file is walked from last line to first so
// existing 1- and 2-file output order stays the same.
func forEachCommand(fileSlices [][]string, placeholders []string, command string, fn func(string)) {
	indices := make([]int, len(fileSlices))
	for i := range indices {
		indices[i] = len(fileSlices[i]) - 1
	}

	for {
		line := command
		for i := range fileSlices {
			line = strings.ReplaceAll(line, "_"+placeholders[i]+"_", fileSlices[i][indices[i]])
		}
		fn(line)

		pos := 0
		for pos < len(indices) {
			if indices[pos] > 0 {
				indices[pos]--
				break
			}
			indices[pos] = len(fileSlices[pos]) - 1
			pos++
		}
		if pos == len(indices) {
			break
		}
	}
}

// readLines reads a whole file into memory and returns a slice of its lines.
func readLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

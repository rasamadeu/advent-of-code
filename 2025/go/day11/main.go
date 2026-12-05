package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

type outputs map[string]struct{}
type devices map[string]outputs

func (o outputs) Has(device string) bool {
	_, ok := o[device]
	return ok
}

func (d devices) Print() {
	for k, outputs := range d {
		fmt.Printf("Key: %s |", k)
		for out := range outputs {
			fmt.Printf(" %s", out)
		}
		fmt.Println()
	}
}

func (d devices) findPathsToOut(
	device, stop string,
	leadingToOut map[string]int,
) int {
	if v, ok := leadingToOut[device]; ok {
		return v
	}
	currentOutputs := d[device]
	if currentOutputs.Has(stop) {
		leadingToOut[device] = 1
		return 1
	}
	n := 0
	for node := range d[device] {
		n += d.findPathsToOut(node, stop, leadingToOut)
	}
	leadingToOut[device] = n
	return n
}

func (d devices) Paths(start, stop string) (n int) {
	leadingToOut := map[string]int{}
	for k := range d[start] {
		n += d.findPathsToOut(k, stop, leadingToOut)
	}
	return n
}

func getDevices(filepath string) (devices, error) {
	dvs := devices{}
	file, err := os.Open(filepath)
	if err != nil {
		return dvs, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		codes := strings.Split(scanner.Text(), " ")
		key := codes[0][:len(codes[0])-1]
		dvs[key] = make(outputs)
		for _, code := range codes[1:] {
			dvs[key][code] = struct{}{}
		}
	}
	return dvs, nil
}

func main() {
	dvs, err := getDevices("./input.dat")
	if err != nil {
		fmt.Println(err)
	}
	start := time.Now()
	fmt.Printf("Part 1: %d %v\n", dvs.Paths("you", "out"), time.Since(start))
	// Going from svr to out passing through dac and fft in any order.
	// This is the same as computing the possibilities
	// svr -> dac -> fft -> out
	// svr -> fft -> dac -> out
	// Just use the first part solution to compute the paths
	start = time.Now()
	N := dvs.Paths("svr", "dac")*dvs.Paths("dac", "fft")*dvs.Paths("fft", "out") +
		dvs.Paths("svr", "fft")*dvs.Paths("fft", "dac")*dvs.Paths("dac", "out")
	fmt.Printf("Part 1: %d %v\n", N, time.Since(start))
}

package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"gonum.org/v1/gonum/stat/combin"
)

type vec []int

func (v vec) Add(u vec) vec {
	w := make(vec, len(v))
	if len(v) != len(u) {
		return w
	}
	for i := range u {
		w[i] = v[i] + u[i]
	}
	return w
}

func (v vec) Mod(n int) vec {
	w := make(vec, len(v))
	for i := range v {
		w[i] = v[i] % n
	}
	return w
}

func (v vec) Compare(u vec) bool {
	for i := range v {
		if v[i] != u[i] {
			return false
		}
	}
	return true
}

type procedure struct {
	indicator, joltage vec
	buttons            []vec
}

func (p procedure) Print() {
	fmt.Println("indicator:", p.indicator)
	fmt.Println("buttons:")
	for _, btn := range p.buttons {
		fmt.Println(btn)
	}
	fmt.Println("joltage:", p.joltage)
}

func getProcedures(filename string) ([]procedure, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	parseIndicator := func(in string) []int {
		indicator := make([]int, len(in)-2)
		for i := 1; i < len(in)-1; i++ {
			n := 0
			if in[i] == '#' {
				n = 1
			}
			indicator[i-1] = n
		}
		return indicator
	}
	parseNums := func(in string) vec {
		numsStr := strings.Split(in[1:len(in)-1], ",")
		nums := make([]int, len(numsStr))
		for i := range numsStr {
			n, _ := strconv.Atoi(numsStr[i])
			nums[i] = n
		}
		return nums
	}
	parseButtons := func(in []string, length int) []vec {
		buttons := make([]vec, len(in))
		for i := range in {
			buttons[i] = make(vec, length)
			for _, j := range parseNums(in[i]) {
				buttons[i][j] = 1
			}
		}
		return buttons
	}

	procedures := []procedure{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Split(line, " ")
		indicator := parseIndicator(fields[0])
		procedures = append(procedures, procedure{
			indicator: indicator,
			buttons:   parseButtons(fields[1:len(fields)-1], len(indicator)),
			joltage:   parseNums(fields[len(fields)-1]),
		})
	}
	return procedures, nil
}

func solution1(p procedure) int {
	n := 1
	// Clicking the same button twice does nothing, so we need to consider
	// only a click per button
	for {
		combs := combin.Combinations(len(p.buttons), n)
		for _, comb := range combs {
			// fmt.Println("Combinations:", comb)
			result := make(vec, len(p.indicator))
			for _, i := range comb {
				// fmt.Println("Current result:", result)
				// fmt.Println("Current button:", p.buttons[i])
				result = result.Add(p.buttons[i])
				// fmt.Println("After result:", result)
			}
			if result.Mod(2).Compare(p.indicator) {
				return n
			}
		}
		n++
	}
}

func main() {
	procedures, err := getProcedures("./test_input.dat")
	if err != nil {
		log.Fatal(err)
	}
	solution := 0
	for _, p := range procedures {
		n := solution1(p)
		solution += n
	}
	procedures[0].Print()
	fmt.Println("Solution:", solution)
}

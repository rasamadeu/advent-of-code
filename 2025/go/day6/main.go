package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strconv"
)

type problem struct {
	nums      []int
	operation func(...int) int
}

func mult(nums ...int) int {
	res := 1
	for _, num := range nums {
		res *= num
	}
	return res
}

func add(nums ...int) int {
	res := 0
	for _, num := range nums {
		res += num
	}
	return res
}

type problemSet []problem

func (ps *problemSet) GetColumnResult(i int) int {
	if i >= len(*ps) {
		return -1
	}
	return (*ps)[i].operation((*ps)[i].nums...)
}

func (ps *problemSet) GetResult() int {
	res := 0
	for i := range *ps {
		res += ps.GetColumnResult(i)
	}
	return res
}

func NewProblemSet1(scanner *bufio.Scanner) problemSet {
	lineFields := [][]string{}
	for scanner.Scan() {
		fields := []string{}
		line := scanner.Text()
		for i := 0; i < len(line); {
			for i < len(line) && line[i] == ' ' {
				i++
			}
			left := i
			for i < len(line) && line[i] != ' ' {
				i++
			}
			right := i
			fields = append(fields, line[left:right])
			i++
		}
		lineFields = append(lineFields, fields)
	}
	ps := problemSet{}
	cols := len(lineFields[0])
	rows := len(lineFields)
	for i := range cols {
		problem := problem{}
		if lineFields[rows-1][i] == "*" {
			problem.operation = mult
		} else {
			problem.operation = add
		}
		for j := range rows - 1 {
			num, _ := strconv.Atoi(lineFields[j][i])
			problem.nums = append(problem.nums, num)
		}
		ps = append(ps, problem)
	}
	return ps
}

func NewProblemSet2(scanner *bufio.Scanner) problemSet {
	lines := []string{}
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	rows := len(lines)
	ps := problemSet{}
	p := problem{}
	newProblem := true
	for i, length := 0, len(lines[0]); i < length; i++ {
		j := 0
		// Check if column has only spaces
		foundNum := false
		for j < rows-1 {
			if lines[j][i] != ' ' {
				foundNum = true
				break
			}
			j++
		}
		// We found the end of the problem.
		// Next iteration we have new Problem
		if !foundNum {
			newProblem = true
			ps = append(ps, p)
			p = problem{}
			continue
		}

		// Get number
		strBuilder := bytes.Buffer{}
		for j < rows-1 && lines[j][i] != ' ' {
			strBuilder.WriteByte(lines[j][i])
			j++
		}
		// If this is a new problem, we need to define the operation
		if newProblem {
			newProblem = false
			if lines[rows-1][i] == '*' {
				p.operation = mult
			} else {
				p.operation = add
			}
		}
		// Append number found to p.nums
		num, _ := strconv.Atoi(strBuilder.String())
		p.nums = append(p.nums, num)
	}
	// Need to append last problem since it ends with
	// newline and not all spaces
	ps = append(ps, p)
	return ps
}

func main() {

	file, err := os.Open("./input.dat")
	if err != nil {
		fmt.Println("Could not open input.dat file")
		return
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	ps := NewProblemSet2(scanner)
	fmt.Println("Solution: ", ps.GetResult())

}

package main

import (
	"bufio"
	"slices"
	"strconv"
	"strings"
)

type entry struct {
	low, high int
}

func (e entry) Contains(n int) bool {
	return n >= e.low && n <= e.high
}

func (e entry) Count() int {
	// The interval is inclusive
	return e.high - e.low + 1
}

type db []entry

func (d *db) Sort() {
	slices.SortFunc(*d, func(left, right entry) int {
		return left.low - right.low
	})
}

func (d *db) Remove(i int) {
	*d = append((*d)[:i], (*d)[i+1:]...)
}

func (d *db) Clean() {
	d.Sort()

	i := 0
	length := len(*d)
	for i < length-1 {
		if (*d)[i].high < (*d)[i+1].low {
			i++
			continue
		}
		(*d)[i].low = min((*d)[i].low, (*d)[i+1].low)
		(*d)[i].high = max((*d)[i].high, (*d)[i+1].high)
		d.Remove(i + 1)
		length--
	}
}

func (d *db) Contains(n int) bool {
	pos := 0
	for ; pos < len(*d); pos++ {
		if (*d)[pos].low > n {
			break
		}
	}
	// The moment we have low > n, it means that n must
	// belong to the previous entry
	pos--
	if pos == -1 {
		return false
	}
	return (*d)[pos].Contains(n)
}

func (d *db) Count() (count int) {
	for _, entry := range *d {
		count += entry.Count()
	}
	return
}

func buildFresh(scanner *bufio.Scanner) db {
	fresh := db{}
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 {
			break
		}
		limits := strings.Split(line, "-")
		low, _ := strconv.Atoi(limits[0])
		high, _ := strconv.Atoi(limits[1])
		fresh = append(fresh, entry{low: low, high: high})
	}
	fresh.Clean()
	return fresh
}

func getDB(scanner *bufio.Scanner) (db, []int) {
	fresh := db{}
	available := []int{}
	// Build fresh
	fresh = buildFresh(scanner)

	// Build available
	for scanner.Scan() {
		foodID, _ := strconv.Atoi(scanner.Text())
		available = append(available, foodID)
	}
	return fresh, available
}

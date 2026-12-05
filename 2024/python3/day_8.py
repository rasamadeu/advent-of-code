#!/bin/python3

from collections import defaultdict
import numpy as np
import pdb


def get_antennas_locations(m):

    antennas = defaultdict(set)
    for i, line in enumerate(m):
        for j, elem in enumerate(line):
            if elem != '.':
                antennas[elem].add((i, j))
    return antennas


def valid_antinode(location, width, height):
    return (location[0] >= 0 and location[0] < width
            and location[1] >= 0 and location[1] < height)


def get_antinodes_1(location_1, location_2):
    diff = np.subtract(location_2, location_1)

    return (
        tuple(np.add(location_2, diff)),
        tuple(np.subtract(location_1, diff))
    )


def get_antinodes_2(location_1, location_2, width, height):
    diff = np.subtract(location_2, location_1)
    antinodes_set = {location_1, location_2}

    current_node = np.add(location_2, diff)
    while valid_antinode(current_node, width, height):
        antinodes_set.add(tuple(current_node))
        current_node = np.add(current_node, diff)

    current_node = np.subtract(location_1, diff)
    while valid_antinode(current_node, width, height):
        antinodes_set.add(tuple(current_node))
        current_node = np.subtract(current_node, diff)

    return antinodes_set


def update_valid_antinodes_1(antinode_set, location_1, location_2, width, height):
    antinodes = get_antinodes_1(
        location_1, location_2)
    for antinode in antinodes:
        if valid_antinode(antinode, width, height):
            antinode_set.add(antinode)
    return antinode_set


def update_valid_antinodes_2(antinode_set, location_1, location_2, width, height):
    antinodes = get_antinodes_2(
        location_1, location_2, width, height)
    antinode_set.update(antinodes)
    return antinode_set


def solution(m, first_part=True):

    height, width = len(m), len(m[0])

    update_valid_antinodes = update_valid_antinodes_2
    if first_part:
        update_valid_antinodes = update_valid_antinodes_1

    antennas = get_antennas_locations(m)
    valid_antinodes = set()
    for locations in antennas.values():
        n_locations = len(locations)
        locations = list(locations)
        for i in range(n_locations - 1):
            for j in range(i + 1, n_locations):
                valid_antinodes = update_valid_antinodes(
                    valid_antinodes,
                    locations[i], locations[j],
                    width, height
                )
    # for x in sorted(valid_antinodes):
    #     print(x)
    return len(valid_antinodes)


def main():
    with open('../day_8.dat', 'r') as f:
        m = list(map(lambda x: x[:-1], f.readlines()))

    print(solution(m))
    print(solution(m, False))


if __name__ == "__main__":
    main()

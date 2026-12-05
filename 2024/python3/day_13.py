#!/bin/python3

import numpy as np

ZERO = 1e-3


def get_info_from_line(line, separator):
    info = line.split(separator)
    info_x = info[1].split(',')[0]
    return np.array([int(info_x), int(info[2])])


def get_machines(input, increment=0):

    machines = []
    for info in input:
        lines = info.split('\n')
        machine = {}
        machine['a'] = get_info_from_line(lines[0], '+')
        machine['b'] = get_info_from_line(lines[1], '+')
        machine['prize'] = get_info_from_line(lines[2], '=') + increment
        machines.append(machine)
    return machines


def get_tokens(machine):

    matrix = np.matrix((machine['a'], machine['b']))
    result = (matrix.T.I * machine['prize'].reshape((2, 1)))
    if result[0, 0] < 0 or result[1, 0] < 0:
        return 0
    if abs(np.round(result[0, 0]) - result[0, 0]) > ZERO:
        return 0
    if abs(np.round(result[1, 0]) - result[1, 0]) > ZERO:
        return 0
    return (np.array((3, 1)) * result)[0, 0]


def main():
    with open('../day_13.dat', 'r') as f:
        input = f.read().split('\n\n')

    machines = get_machines(input, 1e13)
    tokens = 0
    for machine in machines:
        tokens += get_tokens(machine)
    print(tokens)


if __name__ == "__main__":
    main()

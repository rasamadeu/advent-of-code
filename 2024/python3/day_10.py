#!/bin/python3


def get_trailheads(input):
    trailheads = []
    for line in range(len(input)):
        for col in range(len(input[line])):
            if input[line][col] == 0:
                trailheads.append((line, col))

    return trailheads


def get_trailsends(input, x, y):

    if input[x][y] == 9:
        return {(x, y)}

    next = input[x][y] + 1
    trailends_set = set()

    if x + 1 < len(input) and next == input[x + 1][y]:
        trailends_set.update(get_trailsends(input, x + 1, y))
    if x - 1 >= 0 and next == input[x - 1][y]:
        trailends_set.update(get_trailsends(input, x - 1, y))
    if y + 1 < len(input) and next == input[x][y + 1]:
        trailends_set.update(get_trailsends(input, x, y + 1))
    if y - 1 >= 0 and next == input[x][y - 1]:
        trailends_set.update(get_trailsends(input, x, y - 1))

    return trailends_set


def get_trail_rating(input, x, y):

    if input[x][y] == 9:
        return 1

    next = input[x][y] + 1
    rating = 0

    if x + 1 < len(input) and next == input[x + 1][y]:
        rating += get_trail_rating(input, x + 1, y)
    if x - 1 >= 0 and next == input[x - 1][y]:
        rating += get_trail_rating(input, x - 1, y)
    if y + 1 < len(input) and next == input[x][y + 1]:
        rating += get_trail_rating(input, x, y + 1)
    if y - 1 >= 0 and next == input[x][y - 1]:
        rating += get_trail_rating(input, x, y - 1)

    return rating


def get_score_1(input):

    score = 0
    for trailhead in get_trailheads(input):
        trailends = get_trailsends(input, trailhead[0], trailhead[1])
        score += len(trailends)
    return score


def get_score_2(input):

    score = 0
    map_rating = 0
    for trailhead in get_trailheads(input):
        map_rating += get_trail_rating(input, trailhead[0], trailhead[1])
    return map_rating


def main():
    with open('../day_10.dat', 'r') as f:
        input = list(
            map(lambda x: list(map(lambda y: int(y), x[:-1])), f.readlines()))

    print(get_score_1(input))
    print(get_score_2(input))
    return


if __name__ == "__main__":
    main()

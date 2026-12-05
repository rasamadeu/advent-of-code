#!/bin/python3
import pdb

# This solution is super messy and has a lot of copy paste
# First half of the problem is actually clean.
# However, for the second part I wrote conditions for each
# individual type of possible corner. I'm sure there is a
# better way to write this code, but after getting it to work
# I have not yet had the patience to improve it.


def get_initial_pos(input):
    for i, row in enumerate(input):
        for j, elem in enumerate(row):
            if elem != '.':
                return i, j
    return None, None


def new_region(input, y, x, region):

    region.add((y, x))
    char = input[y][x]
    input[y][x] = '.'

    # Left direction
    if (x - 1 >= 0 and input[y][x - 1] == char):
        new_region(input, y, x - 1, region)

    # Right direction
    if (x + 1 < len(input) and input[y][x + 1] == char):
        new_region(input, y, x + 1, region)

    # Up direction
    if (y - 1 >= 0 and input[y - 1][x] == char):
        new_region(input, y - 1, x, region)

    # Down direction
    if (y + 1 < len(input) and input[y + 1][x] == char):
        new_region(input, y + 1, x, region)


def get_regions(input):

    regions = []
    y, x = get_initial_pos(input)
    while y is not None:
        region = set()
        new_region(input, y, x, region)
        regions.append(region)
        y, x = get_initial_pos(input)
    return regions


def get_corners_perimeter_3(y, x, region, not_neighbors):

    up = (y - 1, x)
    down = (y + 1, x)
    right = (y, x + 1)
    left = (y, x - 1)

    count = 2
    if up not in not_neighbors:
        if get_perimeter(y - 1, x + 1, region) == 3:
            count += 1/2
        if get_perimeter(y - 1, x - 1, region) == 3:
            count += 1/2
    elif down not in not_neighbors:
        if get_perimeter(y + 1, x + 1, region) == 3:
            count += 1/2
        if get_perimeter(y + 1, x - 1, region) == 3:
            count += 1/2
    elif right not in not_neighbors:
        if get_perimeter(y + 1, x + 1, region) == 3:
            count += 1/2
        if get_perimeter(y - 1, x + 1, region) == 3:
            count += 1/2
    else:
        if get_perimeter(y + 1, x - 1, region) == 3:
            count += 1/2
        if get_perimeter(y - 1, x - 1, region) == 3:
            count += 1/2
    return count


def get_corners_perimeter_2(y, x, region, not_neighbors):

    up = (y - 1, x)
    down = (y + 1, x)
    right = (y, x + 1)
    left = (y, x - 1)

    corners = 0
    if (up in not_neighbors and down in not_neighbors
            or right in not_neighbors and left in not_neighbors):
        match get_perimeter(y + 1, x + 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2

        match get_perimeter(y + 1, x - 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2

        match get_perimeter(y - 1, x + 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2

        match get_perimeter(y - 1, x - 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2
        return corners

    corners = 1

    if up in not_neighbors and right in not_neighbors:
        match get_perimeter(y + 1, x + 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2
        match get_perimeter(y - 1, x - 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2

    if down in not_neighbors and right in not_neighbors:
        match get_perimeter(y - 1, x + 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2
        match get_perimeter(y + 1, x - 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2

    if down in not_neighbors and left in not_neighbors:
        match get_perimeter(y + 1, x + 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2
        match get_perimeter(y - 1, x - 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2

    if up in not_neighbors and left in not_neighbors:
        match get_perimeter(y - 1, x + 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2
        match get_perimeter(y + 1, x - 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2
    return corners


def get_corners_perimeter_1(y, x, region, not_neighbors):

    up = (y - 1, x)
    down = (y + 1, x)
    right = (y, x + 1)
    left = (y, x - 1)

    corners = 0
    if up in not_neighbors:
        match get_perimeter(y - 1, x + 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2
        match get_perimeter(y - 1, x - 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2

    if right in not_neighbors:
        match get_perimeter(y - 1, x + 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2
        match get_perimeter(y + 1, x + 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2

    if down in not_neighbors:
        match get_perimeter(y + 1, x + 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2
        match get_perimeter(y + 1, x - 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2

    if left in not_neighbors:
        match get_perimeter(y - 1, x - 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2
        match get_perimeter(y + 1, x - 1, region):
            case 3:
                corners += 1
            case 2:
                corners += 1/2
            case 1:
                corners += 1/2
    return corners


def get_corners(y, x, region):
    not_neighbors = get_not_neighbors(y, x, region)
    perimeter = len(not_neighbors)

    # Inside squares
    if perimeter == 0:
        return 0

    # Convex corners
    if perimeter == 4:
        return 4

    if perimeter == 3:
        return get_corners_perimeter_3(y, x, region, not_neighbors)

    if perimeter == 2:
        return get_corners_perimeter_2(y, x, region, not_neighbors)

    return get_corners_perimeter_1(y, x, region, not_neighbors)


def get_not_neighbors(y, x, region):
    not_neighbors = set()
    if (y + 1, x) not in region:
        not_neighbors.add((y + 1, x))
    if (y - 1, x) not in region:
        not_neighbors.add((y - 1, x))
    if (y, x + 1) not in region:
        not_neighbors.add((y, x + 1))
    if (y, x - 1) not in region:
        not_neighbors.add((y, x - 1))
    return not_neighbors


def get_perimeter(y, x, region):
    if (y, x) in region:
        return len(get_not_neighbors(y, x, region))
    else:
        return -1


def fencing_price_1(regions):
    price = 0
    for region in regions:
        perimeter = 0
        for y, x in sorted(region):
            perimeter += get_perimeter(y, x, region)
        price += perimeter * len(region)
    return price


def fencing_price_2(regions):
    price = 0
    for region in regions:
        # Number of corners equal to number of sides
        corners = 0
        for y, x in sorted(region):
            corners += get_corners(y, x, region)
        price += corners * len(region)
    return int(price)


def main():
    with open('../day_12.dat', 'r') as f:
        input = list(map(lambda x: list(x[:-1]), f.readlines()))

    regions = get_regions(input)
    print(fencing_price_1(regions))
    print(fencing_price_2(regions))


if __name__ == "__main__":
    main()

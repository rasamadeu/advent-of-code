from collections import defaultdict
from typing import override

graph = defaultdict(set)
with open("input.dat", "r") as f:
    for line in f:
        ids = line.rstrip().split("-")
        l = int(ids[0])
        for r in ids[1].split(","):
            r = int(r)
            graph[l].add(r)
            graph[r].add(l)

#
# # Part 1
# cur_iter = set(corners)
# while len(graph) != 1:
#     next_iter = set()
#     for id in cur_iter:
#         next_iter |= graph[id]
#         del graph[id]
#     cur_iter = next_iter
# print(graph)

# Inspired by https://www.youtube.com/watch?v=s4xSHrHtA6s
start = [id for id in graph if len(graph[id]) == 2][0]
row = [start, list(graph[start])[0]]
while True:
    prev, cur = row[-2], row[-1]
    possible = graph[cur] - {prev}
    for n in possible:
        if len(graph[n]) == 4:
            continue
        row.append(n)
    if len(graph[row[-1]]) == 2:
        break

grid = [row]
size = len(row)
visited = set(row)
for i in range(size - 1):
    next_row = []
    for n in row:
        next_row.append((graph[n] - visited).pop())
    visited |= set(next_row)
    grid.append(next_row)
    row = next_row

print(grid[(size - 1) // 2][(size - 1) // 2])


class Point:
    def __init__(self, x, y):
        self.x = x
        self.y = y

    def __add__(self, p):
        return Point(self.x + p.x, self.y + p.y)

    def __sub__(self, p):
        return Point(self.x - p.x, self.y - p.y)

    @override
    def __eq__(self, value: object, /) -> bool:
        return self.x == value.x and self.y == value.y

    def rotate(self):
        return Point(self.y, -self.x)

    def reflect(self):
        return Point(self.x, -self.y)

    @override
    def __repr__(self) -> str:
        return f"({self.x},{self.y})"


ids = [1, 2, 3, 2026]
grid_coords = {}
for i, row in enumerate(grid):
    for j, n in enumerate(row):
        if n in ids:
            grid_coords[n] = Point(i, j)

# The grid only has 1 correct orientation. We need to check which one is valid
actual_coords = {
    1: Point(47, 30),
    2: Point(29, 59),
    3: Point(56, 35),
}


def check_grid(coords):
    delta = actual_coords[1] - coords[1]
    coords = {k: v + delta for k, v in grid_coords.items()}
    for k in actual_coords:
        if coords[k] != actual_coords[k]:
            return
    print(coords[2026])


# Check rotations
for i in range(4):
    cur_coords = {k: v.rotate() for k, v in grid_coords.items()}
    grid_coords = cur_coords
    check_grid(cur_coords)

# Check reflections
cur_coords = {k: v.reflect() for k, v in grid_coords.items()}
for i in range(4):
    cur_coords = {k: v.rotate() for k, v in cur_coords.items()}
    grid_coords = cur_coords
    check_grid(cur_coords)

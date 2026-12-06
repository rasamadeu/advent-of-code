from collections import defaultdict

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

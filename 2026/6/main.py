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

cur_iter = set(id for id in graph if len(graph[id]) == 2)
while len(graph) != 1:
    next_iter = set()
    for id in cur_iter:
        next_iter |= graph[id]
        del graph[id]
    cur_iter = next_iter
print(graph)

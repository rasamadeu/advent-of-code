from collections import defaultdict
from functools import reduce

ids = defaultdict(int)

with open("input.dat", "r") as f:
    for line in f:
        ids[int(line.rstrip())] += 1

ids_desc = sorted(ids.keys(), key=lambda id: ids[id], reverse=True)
print(reduce(lambda x, y: x * y, ids_desc[:3]))
print(reduce(lambda x, y: x * y, ids_desc[-3:]))

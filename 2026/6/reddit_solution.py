# solution by 4Hbq (reddit account)
from collections import defaultdict

cross = lambda u, v: u.real * v.imag - u.imag * v.real


G = defaultdict(set)
for line in open("input.dat"):
    u, *vs = eval(line.replace("-", ","))
    for v in vs:
        G[u].add(v)
        G[v].add(u)

m = int(len(G) ** 0.5) - 1


def find(s):
    todo, dist = {s}, {}
    for step in range(len(G)):
        dist |= {u: step for u in todo}
        todo = {v for u in todo for v in G[u]} - {*dist}
    return dist


d = find(next(u for u in G if len(G[u]) == 2))
e = find(next(u for u in G if len(G[u]) == 2 and d[u] == m))
print(next(u for u in G if d[u] == e[u] == m))

a, b, c, t = (complex(d[i], e[i]) for i in (1, 2, 3, 2026))
u, v, w = cross(b - t, c - t), cross(c - t, a - t), cross(a - t, b - t)
print((u * (47 + 30j) + v * (29 + 59j) + w * (56 + 35j)) / (u + v + w))

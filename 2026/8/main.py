data = []
with open("test.dat", "r") as f:
    for line in f.readlines():
        data.append(line.rstrip().split()[-1])
seed = data[0]
start = int(data[1])
size = int(data[2])

# Part one (naive approach)
i = 0
while len(seed) < start + size:
    step = seed[i : 2 * i + 1]
    seed += step[::-1]
    i += 1
start -= 1
print(seed[start : start + size])

# chars = {}
# for i, ch in enumerate(seed):
#     chars.setdefault(ch, []).append(str(i))
# for ch, pos in chars.items():
#     print(f"{ch}: {' '.join(pos)}")

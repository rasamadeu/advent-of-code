with open("input.dat", "r") as f:
    instructions = f.readline()[:-1]

pattern = "roygbv"
code = {c: i for i, c in enumerate(pattern)}
current = "r"
distance = 0
distinct = set()
for wp in instructions:
    distinct.add(wp)
    if code[wp] > code[current]:
        distance += code[wp] - code[current]
    else:
        distance += 6 + code[wp] - code[current]
    current = wp
print(distance)
print(len(instructions) * 6 - len(distinct))

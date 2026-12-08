from typing import override

graph = {}


class Node:
    def __init__(self, code, *, location=None, references=None, vec=None):
        self.code = code
        self.location = location
        self.references = references
        self.vec = vec

    def compute_location(self):
        if self.location:
            return True
        if len(self.references) == 1:
            ref = self.references[0]
            if ref not in graph:
                return False
            loc = graph[ref].location
            if loc:
                self.location = (loc[0] + self.vec[0], loc[1] + self.vec[1])
        else:
            ref_a = self.references[0]
            ref_b = self.references[1]
            if not (ref_a in graph and ref_b in graph):
                return False
            loc_a = graph[ref_a].location
            loc_b = graph[ref_b].location
            if loc_a and loc_b:
                self.location = (
                    (loc_a[0] + loc_b[0]) / 2,
                    (loc_a[1] + loc_b[1]) / 2,
                )
        return self.location

    @override
    def __repr__(self) -> str:
        return f"{self.code}: {self.location}/{self.references}/{self.vec}"


def parse_instruction(line: str):
    fields = line.split(" ")
    node = fields[0]
    if "at" in line:
        point = tuple(int(x) for x in fields[-1].split(","))
        graph[node] = Node(node, location=point)
    elif "from" in line:
        ref = fields[-1]
        vec = [int(x) for x in fields[-3].split(",")]
        graph[node] = Node(node, references=[ref], vec=vec)
    else:
        a, b = fields[-1], fields[-3]
        graph[node] = Node(node, references=[a, b])


with open("input.dat", "r") as f:
    for line in f:
        node = parse_instruction(line.rstrip())

# Part 1
prv = 0
while True:
    codes = set()
    found = False
    for code in graph:
        computed = graph[code].compute_location()
        if computed:
            codes.add(code)
    if prv == len(codes):
        break
    prv = len(codes)
    print(len(codes))
x, y = graph["SHOVEL"].location
print(f"SHOVEL: {int(x)},{int(y)}")

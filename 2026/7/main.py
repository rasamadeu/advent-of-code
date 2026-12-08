def get_point_from_field(field):
    return complex(*(int(x) for x in field.split(",")))


graph = {}
nodes = {}
with open("test.dat", "r") as f:
    n = 0
    i = 0

    def add_node_to_base(node):
        global i
        if node not in nodes:
            nodes[node] = i
            i += 1

    for line in f:
        line = line.rstrip()
        fields = line.split(" ")
        node = fields[0]
        add_node_to_base(node)
        if "at" in line:
            val = get_point_from_field(fields[-1])
            graph.setdefault(node, []).append(["point", val])
        elif "from" in line:
            ref = fields[-1]
            vec = get_point_from_field(fields[-3])
            graph.setdefault(node, []).append(["trans", [ref, vec]])
            add_node_to_base(ref)
        else:
            a, b = fields[-1], fields[-3]
            graph.setdefault(node, []).append(["mid", [a, b]])
            add_node_to_base(a)
            add_node_to_base(b)
        n += 1

nodes_vec = [x[0] for x in sorted(nodes.items(), key=lambda x: x[1])]
m = len(nodes_vec)
A = [[0] * m for _ in range(n)]
B = [0] * n
i = 0
for node, eqs in graph.items():
    j = nodes[node]
    for eq in eqs:
        match eq[0]:
            case "point":
                A[i][j] = 1
                B[i] = eq[1]
            case "trans":
                k = nodes[eq[1][0]]
                v = eq[1][1]
                A[i][j] = 1
                A[i][k] = -1
                B[i] = v
            case "mid":
                k = nodes[eq[1][0]]
                l = nodes[eq[1][1]]
                A[i][j] = 2
                A[i][k] = -1
                A[i][l] = -1
        i += 1


def print_eqs(A, B, nodes_vec):
    sep = "\t"
    print(sep.join(nodes_vec))
    for i, l in enumerate(A):
        print(f"{sep.join(map(str, l))} | {B[i]}")


def swap_rows(A, B, i, j):
    A[i], A[j] = A[j], A[i]
    B[i], B[j] = B[j], B[i]


def swap_cols(A, nodes_vec, i, j):
    nodes_vec[i], nodes_vec[j] = nodes_vec[j], nodes_vec[i]
    for line in A:
        line[i], line[j] = line[j], line[i]


print("BEFORE")
print_eqs(A, B, nodes_vec)

# Reduced row echelon form
i, j = 0, 0
while i < n and j < m:
    pivot, k = A[i][j], i
    while pivot == 0 and k < n - 1:
        k += 1
        pivot = A[k][j]
    if pivot == 0:
        j += 1
        continue
    swap_rows(A, B, i, k)
    for k in range(i + 1, n):
        mul = int(A[k][j] / pivot)
        for l in range(j, m):
            A[k][l] -= A[i][l] * mul
        B[k] -= B[i] * mul
    i += 1
    j += 1

print("AFTER")
print_eqs(A, B, nodes_vec)

# i, j = n-1, m - 1
# while i > 0 and j > 0
#     while A[i][j] == 0:
#         j - 1
#

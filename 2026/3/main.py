def read_trees(filename: str) -> tuple[set[tuple[int, int]], int]:
    trees = set()
    with open(filename, "r") as f:
        for y, line in enumerate(f):
            for x, tree in enumerate(line.rstrip()):
                if tree == "#":
                    trees.add((x, y))
            size = x + 1
    return trees, size


def solution_1(trees: set[tuple[int, int]], size: int) -> int:
    count = 0
    for tree in trees:
        x, y = tree[0], tree[1]
        for i in range(max(x, y) + 1, size):
            side = size - i
            if (
                (x + side, y) in trees
                and (x, y + side) in trees
                and (x + side, y + side) in trees
            ):
                count += 1
    return count


print("Test 1:")
for i in range(1, 4):
    print(solution_1(*read_trees(f"test_{i}.dat")))


def solution_2(trees: set[tuple[int, int]], size: int):
    trees_list = list(trees)
    count = 0
    for ref_tree in trees_list:
        ref_x, ref_y = ref_tree[0], ref_tree[1]
        for cur_tree in trees_list:
            if cur_tree == ref_tree:
                continue
            cur_x, cur_y = cur_tree[0], cur_tree[1]
            delta_x = cur_x - ref_x
            delta_y = cur_y - ref_y
            vertex_ref = (ref_x + delta_y, ref_y - delta_x)
            vertex_cur = (cur_x + delta_y, cur_y - delta_x)
            if vertex_cur in trees and vertex_ref in trees:
                count += 1
            vertex_ref = (ref_x - delta_y, ref_y + delta_x)
            vertex_cur = (cur_x - delta_y, cur_y + delta_x)
            if vertex_cur in trees and vertex_ref in trees:
                count += 1
    return count / 8


print("Test 2:")
for i in range(1, 9):
    print(solution_2(*read_trees(f"test_{i}.dat")))


print("Solutions:")
trees, size = read_trees("input.dat")
print(solution_1(trees, size))
print(solution_2(trees, size))

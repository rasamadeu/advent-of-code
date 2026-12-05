from itertools import combinations_with_replacement, permutations

with open("input.dat", "r") as f:
    codes = [line.rstrip() for line in f]
UNKNOWN = "?"


def get_barcode_from_code(code: str) -> str:
    colors = set(c for c in code if c != "?")
    n = len(colors)
    if n == 0:
        return "r"
    elif n == 1:
        return colors.pop()

    while True:
        for seq in get_possible_sequences(list(colors), n):
            seq = "".join(seq)
            found = True
            for i, char in enumerate(code):
                if not (char == UNKNOWN or char == seq[i % n]):
                    found = False
                    break
            if found:
                return seq
        n += 1


def get_possible_sequences(colors, n):
    extra = n - len(colors)
    if extra == 0:
        return permutations(colors, n)
    elems = []
    for extra_elems in combinations_with_replacement(colors, extra):
        elems.extend(permutations(colors + list(extra_elems), n))
    return elems


# Tests
for code in ("rgbrgbrgbr", "?rv", "o??v???y", "??bg?v??", "??b?????", "???"):
    print(f"{code}: {get_barcode_from_code(code)}")
#
# total = 0
# for code in codes:
#     total += len(get_barcode_from_code(code))
# print(total)
#
# final_code = "".join(codes)
# print(len(get_barcode_from_code(final_code)))

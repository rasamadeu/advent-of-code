def press(num):
    def closure(n):
        return n * 10 + num

    return closure


def mult(num):
    def closure(n):
        return n * num

    return closure


def div(num):
    def closure(n):
        return int(n / num)

    return closure


def change(before, after):
    def closure(n):
        if before == 0 and n == 0:
            return after
        return int(str(n).replace(before, after))

    return closure


def oct(n):
    i = 1
    exp = 0
    while i <= n:
        i *= 8
        exp += 1
    num = 0
    while i > 1:
        i /= 8
        exp -= 1
        num += int(n / i) * 10**exp
        n -= i * int(n / i)
    return num


def backspace(n):
    return int(n / 10)


def read_buttons(filename):
    with open(filename, "r") as f:
        buttons = [x[1:-1] for x in f.readline()[:-1].split(" ")]
    ops = {}
    for button in buttons:
        if button == "bksp":
            foo = backspace
        elif button == "oct":
            foo = oct
        elif len(button) == 4:
            foo = change(button[0], button[-1])
        elif button.startswith("*"):
            foo = mult(int(button[-1]))
        elif button.startswith("/"):
            foo = div(int(button[-1]))
        else:
            foo = press(int(button[-1]))
        ops[button] = foo
    return ops


nums = set()
ops = read_buttons("test.dat").values()
MAX_VALUE = 9999


def get_next_numbers(num):
    next_nums = {num}
    while next_nums:
        cur = next_nums.pop()
        nums.add(cur)
        for op in ops:
            next = op(cur)
            if next in nums or next > MAX_VALUE:
                continue
            next_nums.add(next)


get_next_numbers(0)
print(sum(nums))

# First part
# for i in range(4):
#     for comb in product(ops.keys(), repeat=i):
#         num = 0
#         for k in comb:
#             num = ops[k](num)
#         nums.add(num)
# print(sum(nums))

#!/bin/python3

from collections import defaultdict

BLINK_DICT = {}

'''
    The linked list solution works for the first part, but its time and space complexity explodes
    for the second part.
class Stone():
    def __init__(self, value, next_stone):
        self.value = value
        self.next_stone = next_stone

    def transform(self):
        if self.value == 0:
            self.value = 1
            return self.next_stone

        string_value = str(self.value)
        if len(string_value) % 2 == 0:
            left_value = int(string_value[:len(string_value)//2])
            right_value = int(string_value[len(string_value)//2:])
            self.value = left_value
            self.next_stone = Stone(right_value, self.next_stone)
            return self.next_stone.next_stone

        self.value *= 2024
        return self.next_stone


class Arrangement_Stones():
    def __init__(self, values_list):
        tail = None
        for val in values_list[::-1]:
            tail = Stone(val, tail)
        self.head = tail

    def __str__(self):
        val_list = [self.head.value]
        next_stone = self.head.next_stone
        while next_stone is not None:
            val_list.append(next_stone.value)
            next_stone = next_stone.next_stone
        return f"{val_list}"

    def blink_n_times(self, n):
        for i in range(n):
            stone = self.head
            while stone is not None:
                stone = stone.transform()
            print(i)

    def count_stones(self):
        i = 0
        stone = self.head
        while stone is not None:
            i += 1
            stone = stone.next_stone
        return i


def main():
    with open('../day_11.dat', 'r') as f:
        m = list(map(lambda x: int(x), f.readline().split()))
    arrangement = Arrangement_Stones(m)
    arrangement.blink_n_times(25)
    print(arrangement.count_stones())
    arrangement = Arrangement_Stones([0])
    arrangement.blink_n_times(75)
    print(arrangement.count_stones())
'''


def transform(value):
    if value == 0:
        return [1]

    string_value = str(value)
    if len(string_value) % 2 == 0:
        left_value = int(string_value[:len(string_value)//2])
        right_value = int(string_value[len(string_value)//2:])
        return [left_value, right_value]

    return [value * 2024]


def main():
    with open('../day_11.dat', 'r') as f:
        input = list(map(lambda x: int(x), f.readline().split()))

    old_stones = {x: 1 for x in input}
    for _ in range(75):
        new_stones = defaultdict(int)
        for key, n in old_stones.items():
            for val in transform(key):
                new_stones[val] += n
        old_stones = new_stones
    print(sum(old_stones.values()))


if __name__ == "__main__":
    main()

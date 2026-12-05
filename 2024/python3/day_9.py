#!/bin/python3

import pdb


def checksum(filesystem):
    sum = 0
    answers = []
    for pos, id in enumerate(filesystem):
        if id is not None:
            sum += pos * id
            answers.append((pos, id, sum))
    return sum


def get_files(input):

    files = []
    for i in range(len(input)):
        num = int(input[i])
        if i % 2 == 0:
            file = {'size': num}
        else:
            file['space'] = num
            files.append(file)

    # Last file has no espace after it
    file['space'] = 0
    files.append(file)

    return files


def get_filesystem_1(files):

    left, right = 0, len(files) - 1
    write_new_left = True
    filesystem = []

    while left < right:
        left_file = files[left]
        right_file = files[right]
        if write_new_left:
            filesystem += [left] * left_file['size']
        if left_file['space'] <= right_file['size']:
            filesystem += [right] * left_file['space']
            right_file['size'] -= left_file['space']
            left_file['space'] = 0
            left += 1
            write_new_left = True
        if left_file['space'] > right_file['size']:
            filesystem += [right] * right_file['size']
            left_file['space'] -= right_file['size']
            right -= 1
            write_new_left = False

    filesystem += [right] * right_file['size']
    return filesystem


def get_filesystem_2(files):

    # Preprocess filesystem
    filesystem = []
    for i, file in enumerate(files):
        file['pos'] = len(filesystem)
        filesystem += [i] * file['size'] + [None] * file['space']

    for right in range(len(files) - 1, 0, -1):
        right_file = files[right]
        space_counter = 0
        # Only check positions up to the initial position of right file
        for pos in range(right_file['pos']):
            elem = filesystem[pos]
            if elem is None:
                space_counter += 1
            else:
                space_counter = 0
            if space_counter == right_file['size']:
                filesystem[pos - right_file['size'] +
                           1: pos + 1] = [right] * right_file['size']
                filesystem[right_file['pos']:
                           right_file['pos'] + right_file['size']] = (
                    [None] * right_file['size'])
                break

    return filesystem


def main():
    with open('../day_9.dat', 'r') as f:
        input = f.readline()[:-1]
    files = get_files(input)

    # NOTE: The second part of the problem was giving the wrong
    # answers because get_filesystem_1 changes files inside its function!!!
    # print(checksum(get_filesystem_1(files)))
    # print(checksum(get_filesystem_2(files)))

    print(checksum(get_filesystem_1(get_files(input))))
    print(checksum(get_filesystem_2(get_files(input))))


if __name__ == "__main__":
    main()

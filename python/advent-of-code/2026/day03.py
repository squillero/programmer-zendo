# Advent of Code 2026 | https://adventofcode.com/2026/day/3
# Author: Giovanni Squillero <giovanni.squillero@polito.it>
# Copyright © 2026 Giovanni Squillero / Politecnico di Torino
# https://github.com/squillero/programmer-zendo
# Free under certain conditions; see LICENSE for details.


from pathlib import Path


def read_map():
    script = Path(__file__).resolve()
    filename = script.with_name(f"{script.stem}-input.txt")
    forest = set()
    with open(filename) as file:
        for r, line in enumerate(file):
            for c, square in enumerate(line):
                if square == "#":
                    forest.add((r, c))
    return forest


def count_squares(map, starting_pos, max_size):
    row, col = starting_pos
    num_squares = 0
    for s in range(1, max_size):
        if map[row][col + s] == "#" and map[row + s][col] == "#" and map[row + s][col + s] == "#":
            # print(f"Found square: {row}-{col} -> {row + s}-{col + s}")
            num_squares += 1
    return num_squares


def main():
    forest = read_map()
    dim = max(max(*t) for t in forest)

    tot_squares = 0
    for r, c in forest:
        for o in range(1, dim + 1):
            if (r, c + o) in forest and (r + o, c) in forest and (r + o, c + o) in forest:
                tot_squares += 1
    print(f"Part one: {tot_squares}")

    tot_squares = 0
    for r, c in forest:
        for o in range(1, dim + 1):
            for rot in range(0, dim):
                if (
                    (r + rot, c + rot + o) in forest
                    and (r + rot + o, c + rot) in forest
                    and (r + rot + o, c + rot + o) in forest
                ):
                    tot_squares += 1
    print(f"Part one: {tot_squares}")


if __name__ == "__main__":
    main()

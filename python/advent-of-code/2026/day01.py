# Advent of Code 2026 | https://adventofcode.com/2026/day/1
# Author: Giovanni Squillero <giovanni.squillero@polito.it>
# Copyright © 2026 Giovanni Squillero / Politecnico di Torino
# https://github.com/squillero/programmer-zendo
# Free under certain conditions — see the license for details.


from collections import Counter
from math import prod
from pathlib import Path


def read_container():
    script = Path(__file__).resolve()
    filename = script.with_name(f"{script.stem}-input.txt")
    with open(filename) as file:
        return map(int, file.read().split())


def main():
    containers = Counter(read_container())
    print(prod(i for i, _ in containers.most_common(3)))
    sorted_by_usage = sorted(containers, key=lambda c: containers[c])
    print(prod(sorted_by_usage[:3]))


if __name__ == "__main__":
    main()

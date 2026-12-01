# Advent of Code 2026 | https://adventofcode.com/2026/day/1
# Author: Giovanni Squillero <giovanni.squillero@polito.it>
# Copyright © 2026 Giovanni Squillero / Politecnico di Torino
# https://github.com/squillero/programmer-zendo
# Free under certain conditions — see the license for details.


from collections import Counter
from heapq import nsmallest
from math import prod
from pathlib import Path


def read_containers() -> Counter[int]:
    """Counts how often each container id appears in the day's input file."""
    script = Path(__file__).resolve()
    filename = script.with_name(f"{script.stem}-input.txt")
    return Counter(map(int, filename.read_text().split()))


def main() -> None:
    """Prints the solutions to both parts of the puzzle."""
    usage = read_containers()
    print(prod(i for i, _ in usage.most_common(3)))
    print(prod(nsmallest(3, usage, key=lambda i: usage[i])))


if __name__ == "__main__":
    main()

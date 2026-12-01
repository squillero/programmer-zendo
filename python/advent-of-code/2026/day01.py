# Advent of Code 2026 | https://adventofcode.com/2026/day/1
# Author: Giovanni Squillero <giovanni.squillero@polito.it>
# Copyright © 2026 Giovanni Squillero / Politecnico di Torino
# https://github.com/squillero/programmer-zendo
# Free under certain conditions — see the license for details.


from collections import Counter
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
    by_usage = sorted(usage, key=lambda i: usage[i])
    print(prod(by_usage[-3:]))
    print(prod(by_usage[:3]))


if __name__ == "__main__":
    main()

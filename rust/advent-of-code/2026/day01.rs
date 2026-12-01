// Advent of Code 2026 | https://adventofcode.com/2026/day/1
// Author: Giovanni Squillero <giovanni.squillero@polito.it>
// Copyright © 2026 Giovanni Squillero / Politecnico di Torino
// https://github.com/squillero/programmer-zendo
// Free under certain conditions — see the license for details.

use std::collections::HashMap;
use std::error::Error;
use std::fs;
use std::path::Path;

const FILE_NAME: &str = "day01-input.txt";

/// Counts how often each container id appears in the day's input file.
fn read_containers() -> Result<HashMap<u64, u64>, Box<dyn Error>> {
    // The input lives next to the source, wherever cargo is run from.
    let path = Path::new(env!("CARGO_MANIFEST_DIR")).join(FILE_NAME);
    let mut usage = HashMap::new();
    for field in fs::read_to_string(path)?.split_whitespace() {
        *usage.entry(field.parse()?).or_insert(0) += 1;
    }
    Ok(usage)
}

/// Prints the solutions to both parts of the puzzle.
fn main() -> Result<(), Box<dyn Error>> {
    let usage = read_containers()?;
    let mut by_usage: Vec<u64> = usage.keys().copied().collect();
    by_usage.sort_unstable_by_key(|id| usage[id]);
    println!("{}", by_usage.iter().rev().take(3).product::<u64>());
    println!("{}", by_usage.iter().take(3).product::<u64>());
    Ok(())
}

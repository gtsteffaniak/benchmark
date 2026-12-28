#!/usr/bin/env python3
import sys

from finale.compute import warm_matrix
from finale.service import parse_config, run


def main():
    mode, workers, stages = parse_config(sys.argv[1:])
    warm_matrix(32)
    jobs, workers, stages, checksum = run(mode, workers, stages)
    print(
        f"RESULT version=1 program=20-full-finale mode={mode} "
        f"jobs={jobs} workers={workers} stages={stages} checksum={checksum:016x}"
    )


if __name__ == "__main__":
    main()

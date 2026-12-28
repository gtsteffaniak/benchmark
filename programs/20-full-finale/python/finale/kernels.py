from finale.fnv import OFFSET, u64
from finale.kernelsrc import k01
from finale.kernelsrc import k02
from finale.kernelsrc import k03
from finale.kernelsrc import k04
from finale.kernelsrc import k05
from finale.kernelsrc import k06
from finale.kernelsrc import k07
from finale.kernelsrc import k08
from finale.kernelsrc import k09
from finale.kernelsrc import k10
from finale.kernelsrc import k11
from finale.kernelsrc import k12
from finale.kernelsrc import k13
from finale.kernelsrc import k14
from finale.kernelsrc import k15
from finale.kernelsrc import k16
from finale.kernelsrc import k17
from finale.kernelsrc import k18
from finale.kernelsrc import k19


def catalog():
    return [
        (1, k01.checksum),
        (2, k02.checksum),
        (3, k03.checksum),
        (4, k04.checksum),
        (5, k05.checksum),
        (6, k06.checksum),
        (7, k07.checksum),
        (8, k08.checksum),
        (9, k09.checksum),
        (10, k10.checksum),
        (11, k11.checksum),
        (12, k12.checksum),
        (13, k13.checksum),
        (14, k14.checksum),
        (15, k15.checksum),
        (16, k16.checksum),
        (17, k17.checksum),
        (18, k18.checksum),
        (19, k19.checksum),
    ]


def fold(results):
    results = sorted(results, key=lambda r: r[0])
    h = OFFSET
    for job_id, hash_ in results:
        h = u64(h, job_id)
        h = u64(h, hash_)
    return h

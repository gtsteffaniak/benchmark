use crate::fnv;
use crate::workerpool::ResultItem;

#[path = "kernels/k01.rs"]
pub mod k01;
#[path = "kernels/k02.rs"]
pub mod k02;
#[path = "kernels/k03.rs"]
pub mod k03;
#[path = "kernels/k04.rs"]
pub mod k04;
#[path = "kernels/k05.rs"]
pub mod k05;
#[path = "kernels/k06.rs"]
pub mod k06;
#[path = "kernels/k07.rs"]
pub mod k07;
#[path = "kernels/k08.rs"]
pub mod k08;
#[path = "kernels/k09.rs"]
pub mod k09;
#[path = "kernels/k10.rs"]
pub mod k10;
#[path = "kernels/k11.rs"]
pub mod k11;
#[path = "kernels/k12.rs"]
pub mod k12;
#[path = "kernels/k13.rs"]
pub mod k13;
#[path = "kernels/k14.rs"]
pub mod k14;
#[path = "kernels/k15.rs"]
pub mod k15;
#[path = "kernels/k16.rs"]
pub mod k16;
#[path = "kernels/k17.rs"]
pub mod k17;
#[path = "kernels/k18.rs"]
pub mod k18;
#[path = "kernels/k19.rs"]
pub mod k19;

pub fn catalog() -> Vec<(i32, fn() -> u64)> {
    vec![
        (1, k01::checksum),
        (2, k02::checksum),
        (3, k03::checksum),
        (4, k04::checksum),
        (5, k05::checksum),
        (6, k06::checksum),
        (7, k07::checksum),
        (8, k08::checksum),
        (9, k09::checksum),
        (10, k10::checksum),
        (11, k11::checksum),
        (12, k12::checksum),
        (13, k13::checksum),
        (14, k14::checksum),
        (15, k15::checksum),
        (16, k16::checksum),
        (17, k17::checksum),
        (18, k18::checksum),
        (19, k19::checksum)
    ]
}

pub fn fold(mut results: Vec<ResultItem>) -> u64 {
    results.sort_by_key(|r| r.id);
    let mut h = fnv::OFFSET;
    for r in results {
        h = fnv::u64(h, r.id as u64);
        h = fnv::u64(h, r.hash);
    }
    h
}

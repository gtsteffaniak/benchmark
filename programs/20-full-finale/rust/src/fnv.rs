pub const OFFSET: u64 = 0xcbf29ce484222325;
pub const PRIME: u64 = 0x100000001b3;

pub fn u64(mut h: u64, x: u64) -> u64 {
    h ^= x;
    let mut shift = 0;
    while shift < 64 {
        let b = ((x >> shift) & 0xff) as u64;
        h ^= b;
        h = h.wrapping_mul(PRIME);
        shift += 8;
    }
    h
}

pub fn bytes(data: &[u8]) -> u64 {
    let mut h = OFFSET;
    for &b in data {
        h ^= b as u64;
        h = h.wrapping_mul(PRIME);
    }
    h
}

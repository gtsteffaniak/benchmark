use std::env;

const FNV_OFFSET: u64 = 0xcbf29ce484222325;
const FNV_PRIME: u64 = 0x100000001b3;
const DT: f64 = 0.01;
const G: f64 = 6.67430e-11;

fn fnv1a64_float(mut h: u64, x: f64) -> u64 {
    let bits = x.to_bits();
    h ^= bits;
    let mut shift = 0;
    while shift < 64 {
        let b = ((bits >> shift) & 0xff) as u8;
        h ^= b as u64;
        h = h.wrapping_mul(FNV_PRIME);
        shift += 8;
    }
    h
}

fn workload_i64(key: &str) -> Option<i64> {
    let raw = env::var("BENCH_WORKLOAD").ok()?;
    if raw.is_empty() {
        return None;
    }
    let pat = format!("\"{}\"", key);
    let idx = raw.find(&pat)?;
    let rest = raw[idx + pat.len()..].trim_start();
    let rest = rest.strip_prefix(':')?.trim_start();
    let mut end = 0;
    let bytes = rest.as_bytes();
    if end < bytes.len() && (bytes[end] == b'-' || bytes[end] == b'+') {
        end += 1;
    }
    while end < bytes.len() && (bytes[end].is_ascii_digit() || bytes[end] == b'.') {
        end += 1;
    }
    if end == 0 {
        return None;
    }
    rest[..end].parse::<f64>().ok().map(|v| v as i64)
}

fn energy(pos: &[[f64; 3]], vel: &[[f64; 3]], mass: &[f64]) -> f64 {
    let n = mass.len();
    let mut e = 0.0;
    for i in 0..n {
        e += 0.5 * mass[i] * (vel[i][0] * vel[i][0] + vel[i][1] * vel[i][1] + vel[i][2] * vel[i][2]);
    }
    for i in 0..n {
        for j in (i + 1)..n {
            let dx = pos[j][0] - pos[i][0];
            let dy = pos[j][1] - pos[i][1];
            let dz = pos[j][2] - pos[i][2];
            let dist = (dx * dx + dy * dy + dz * dz + 1e-9).sqrt();
            e -= G * mass[i] * mass[j] / dist;
        }
    }
    e
}

fn step_bodies(pos: &mut [[f64; 3]], vel: &mut [[f64; 3]], mass: &[f64]) {
    let n = mass.len();
    let mut ax = vec![0.0; n];
    let mut ay = vec![0.0; n];
    let mut az = vec![0.0; n];
    for i in 0..n {
        for j in 0..n {
            if i == j {
                continue;
            }
            let dx = pos[j][0] - pos[i][0];
            let dy = pos[j][1] - pos[i][1];
            let dz = pos[j][2] - pos[i][2];
            let dist2 = dx * dx + dy * dy + dz * dz + 1e-9;
            let dist = dist2.sqrt();
            let f = G * mass[j] / (dist2 * dist);
            ax[i] += f * dx;
            ay[i] += f * dy;
            az[i] += f * dz;
        }
    }
    for i in 0..n {
        vel[i][0] += ax[i] * DT;
        vel[i][1] += ay[i] * DT;
        vel[i][2] += az[i] * DT;
        pos[i][0] += vel[i][0] * DT;
        pos[i][1] += vel[i][1] * DT;
        pos[i][2] += vel[i][2] * DT;
    }
}

fn main() {
    let args: Vec<String> = env::args().skip(1).collect();
    let mut mode = "verify".to_string();
    for a in &args {
        if let Some(m) = a.strip_prefix("--mode=") {
            mode = m.to_string();
        }
    }
    if mode != "verify" && mode != "bench" {
        mode = "verify".to_string();
    }
    let mut bodies: i64 = 5;
    let mut steps: i64 = if mode == "bench" { 10_000_000 } else { 100_000 };
    if let Some(v) = workload_i64("bodies") {
        bodies = v;
    }
    if let Some(v) = workload_i64("steps") {
        steps = v;
    }
    let nb = bodies as usize;
    let mut pos = vec![[0.0; 3]; nb];
    let mut vel = vec![[0.0; 3]; nb];
    let mut mass = vec![0.0; nb];
    for i in 0..nb {
        mass[i] = 1.0 + (i as f64) * 0.3;
        pos[i] = [(i as f64) * 1.5, (i as f64) * 0.7, (i as f64) * -0.2];
        vel[i] = [0.1 * (i as f64), -0.05 * (i as f64), 0.02];
    }
    let mut h = FNV_OFFSET;
    for s in 0..steps {
        if s % 1000 == 0 {
            h = fnv1a64_float(h, energy(&pos, &vel, &mass));
        }
        step_bodies(&mut pos, &mut vel, &mass);
    }
    h = fnv1a64_float(h, energy(&pos, &vel, &mass));
    println!(
        "RESULT version=1 program=05-nbody mode={} bodies={} steps={} energy_checksum={:016x}",
        mode, bodies, steps, h
    );
}

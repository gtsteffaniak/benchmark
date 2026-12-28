pub fn warm_matrix(mut n: usize) -> u64 {
    if n < 8 {
        n = 8;
    }
    let mut a = vec![vec![0i32; n]; n];
    let mut b = vec![vec![0i32; n]; n];
    let mut c = vec![vec![0i32; n]; n];
    for i in 0..n {
        for j in 0..n {
            a[i][j] = ((i * 31 + j) % 97) as i32;
            b[i][j] = ((j * 17 + i) % 89) as i32;
        }
    }
    let mut sum = 0i32;
    for i in 0..n {
        for k in 0..n {
            for j in 0..n {
                c[i][j] += a[i][k] * b[k][j];
            }
        }
        for j in 0..n {
            sum += c[i][j];
        }
    }
    sum as u64
}

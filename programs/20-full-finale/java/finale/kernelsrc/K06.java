package finale.kernelsrc;

import finale.Fnv;

/** 06-matrix-mul */
public final class K06 {
    private K06() {}

    private static long[][] gen(int n, int seed) {
        long[][] m = new long[n][n];
        for (int i = 0; i < n; i++) {
            for (int j = 0; j < n; j++) m[i][j] = (i * seed + j) % 9973;
        }
        return m;
    }

    public static long checksum() {
        int n = Support.workload("size", 64);
        long[][] a = gen(n, 3);
        long[][] b = gen(n, 7);
        long[][] c = new long[n][n];
        for (int i = 0; i < n; i++) {
            for (int k = 0; k < n; k++) {
                long aik = a[i][k];
                if (aik == 0) continue;
                for (int j = 0; j < n; j++) c[i][j] += aik * b[k][j];
            }
        }
        long h = Fnv.OFFSET;
        long sum = 0;
        for (int i = 0; i < n; i++) {
            for (int j = 0; j < n; j++) {
                sum += c[i][j];
                if ((i + j) % 11 == 0) h = Fnv.u64(h, c[i][j]);
            }
        }
        return Fnv.u64(h, sum);
    }
}

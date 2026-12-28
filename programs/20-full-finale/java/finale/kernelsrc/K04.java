package finale.kernelsrc;

import finale.Fnv;

/** 04-primes-sieve */
public final class K04 {
    private K04() {}

    public static long checksum() {
        int limit = Support.workload("limit", 1_000_000);
        long h = Fnv.OFFSET;
        if (limit < 2) return h;
        boolean[] composite = new boolean[limit];
        for (int i = 2; i < limit; i++) {
            if (composite[i]) continue;
            h = Fnv.u64(h, i);
            for (int j = i + i; j < limit; j += i) composite[j] = true;
        }
        return h;
    }
}

package finale;

public final class Fnv {
    public static final long OFFSET = 0xcbf29ce484222325L;
    public static final long PRIME = 0x100000001b3L;

    private Fnv() {}

    public static long u64(long h, long x) {
        h ^= x;
        for (int shift = 0; shift < 64; shift += 8) {
            long b = (x >>> shift) & 0xffL;
            h ^= b;
            h *= PRIME;
        }
        return h;
    }
}

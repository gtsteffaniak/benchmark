public class Main {
    static final long FNV_OFFSET = 0xcbf29ce484222325L;
    static final long FNV_PRIME = 0x100000001b3L;

    static long fnv1a64U64(long h, long x) {
        h ^= x;
        for (int shift = 0; shift < 64; shift += 8) {
            long b = (x >>> shift) & 0xffL;
            h ^= b;
            h *= FNV_PRIME;
        }
        return h;
    }

    static Long workloadLong(String key) {
        String raw = System.getenv("BENCH_WORKLOAD");
        if (raw == null || raw.isEmpty()) return null;
        String pat = "\"" + key + "\"";
        int idx = raw.indexOf(pat);
        if (idx < 0) return null;
        int i = idx + pat.length();
        while (i < raw.length() && (raw.charAt(i) == ' ' || raw.charAt(i) == '\t')) i++;
        if (i >= raw.length() || raw.charAt(i) != ':') return null;
        i++;
        while (i < raw.length() && (raw.charAt(i) == ' ' || raw.charAt(i) == '\t')) i++;
        int start = i;
        if (i < raw.length() && (raw.charAt(i) == '-' || raw.charAt(i) == '+')) i++;
        while (i < raw.length()) {
            char c = raw.charAt(i);
            if ((c >= '0' && c <= '9') || c == '.') i++;
            else break;
        }
        if (i == start) return null;
        try {
            return (long) Double.parseDouble(raw.substring(start, i));
        } catch (NumberFormatException e) {
            return null;
        }
    }

    public static void main(String[] args) {
        String mode = "verify";
        for (String a : args) {
            if (a.startsWith("--mode=")) mode = a.substring(7);
        }
        if (!mode.equals("verify") && !mode.equals("bench")) mode = "verify";
        long limit = mode.equals("bench") ? 50000000L : 1000000L;
        Long ov = workloadLong("limit");
        if (ov != null) limit = ov;

        int primes = 0;
        long h = FNV_OFFSET;
        if (limit >= 2) {
            byte[] flags = new byte[(int) limit];
            java.util.Arrays.fill(flags, (byte) 1);
            flags[0] = 0;
            flags[1] = 0;
            for (int i = 2; i < limit; i++) {
                if (flags[i] == 0) continue;
                primes++;
                h = fnv1a64U64(h, i);
                for (int j = i + i; j < limit; j += i) flags[j] = 0;
            }
        }
        System.out.printf("RESULT version=1 program=04-primes-sieve mode=%s limit=%d primes=%d checksum=%016x%n",
                mode, limit, primes, h);
    }
}

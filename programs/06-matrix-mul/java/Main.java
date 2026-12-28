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
        int n = mode.equals("bench") ? 600 : 64;
        Long ov = workloadLong("size");
        if (ov != null) n = ov.intValue();

        long[][] a = new long[n][n];
        long[][] b = new long[n][n];
        long[][] c = new long[n][n];
        for (int i = 0; i < n; i++) {
            for (int j = 0; j < n; j++) {
                a[i][j] = (i * 3 + j) % 9973;
                b[i][j] = (i * 7 + j) % 9973;
            }
        }
        for (int i = 0; i < n; i++) {
            for (int k = 0; k < n; k++) {
                long aik = a[i][k];
                if (aik == 0) continue;
                for (int j = 0; j < n; j++) c[i][j] += aik * b[k][j];
            }
        }
        long h = FNV_OFFSET;
        long sum = 0;
        for (int i = 0; i < n; i++) {
            for (int j = 0; j < n; j++) {
                long v = c[i][j];
                sum += v;
                if ((i + j) % 11 == 0) h = fnv1a64U64(h, v);
            }
        }
        h = fnv1a64U64(h, sum);
        System.out.printf("RESULT version=1 program=06-matrix-mul mode=%s size=%d checksum=%016x%n",
                mode, n, h);
    }
}

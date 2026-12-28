import java.io.BufferedReader;
import java.io.FileInputStream;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

public class Main {
    static final long FNV_OFFSET = 0xcbf29ce484222325L;
    static final long FNV_PRIME = 0x100000001b3L;

    static long fnv1a64U64(long h, long x) {
        h ^= x;
        for (int shift = 0; shift < 64; shift += 8) {
            h ^= (x >>> shift) & 0xffL;
            h *= FNV_PRIME;
        }
        return h;
    }

    static long fnv1a64Bytes(String s) {
        long h = FNV_OFFSET;
        byte[] data = s.getBytes(StandardCharsets.UTF_8);
        for (byte b : data) {
            h ^= (b & 0xffL);
            h *= FNV_PRIME;
        }
        return h;
    }

    static class Lru {
        final int cap;
        final List<String> keys = new ArrayList<>();
        final Map<String, String> map = new HashMap<>();

        Lru(int c) {
            cap = c;
        }

        String get(String k) {
            if (!map.containsKey(k)) return null;
            String v = map.get(k);
            keys.remove(k);
            keys.add(k);
            return v;
        }

        String put(String k, String v) {
            if (map.containsKey(k)) {
                map.put(k, v);
                keys.remove(k);
                keys.add(k);
                return null;
            }
            map.put(k, v);
            keys.add(k);
            if (keys.size() > cap) {
                String ev = keys.remove(0);
                map.remove(ev);
                return ev;
            }
            return null;
        }

        String order() {
            return String.join(",", keys);
        }
    }

    public static void main(String[] args) throws Exception {
        String mode = "verify";
        String fixture = System.getenv("BENCH_FIXTURE");
        if (fixture == null) fixture = "";
        for (String a : args) {
            if (a.startsWith("--mode=")) mode = a.substring(7);
            else if (!a.isEmpty() && a.charAt(0) != '-' && fixture.isEmpty()) fixture = a;
        }
        if (!mode.equals("verify") && !mode.equals("bench")) mode = "verify";
        int limit = mode.equals("bench") ? 2000000 : 50000;
        int capacity = 256;
        boolean useBenchGen = mode.equals("bench") && fixture.isEmpty();
        if (fixture.isEmpty() && mode.equals("verify")) {
            fixture = "../fixtures/ops-tiny.txt";
        }
        Lru cache = new Lru(capacity);
        int[] hits = {0};
        int[] evictions = {0};
        long[] h = {FNV_OFFSET};
        java.util.function.Consumer<String> apply = line -> {
            String[] f = line.trim().split("\\s+");
            if (f.length == 0) return;
            if ("PUT".equals(f[0]) && f.length >= 3) {
                String ev = cache.put(f[1], f[2]);
                if (ev != null) {
                    evictions[0]++;
                    h[0] = fnv1a64Bytes(ev);
                }
            } else if ("GET".equals(f[0]) && f.length >= 2) {
                String v = cache.get(f[1]);
                if (v != null) {
                    hits[0]++;
                    h[0] = fnv1a64Bytes(v);
                }
            }
        };
        if (useBenchGen) {
            for (int i = 0; i < limit; i++) {
                String line = (i % 3 == 0)
                        ? "PUT k" + i + " " + i
                        : "GET k" + ((i * 7) % 512);
                apply.accept(line);
            }
        } else {
            try (BufferedReader br = new BufferedReader(
                    new InputStreamReader(new FileInputStream(fixture), StandardCharsets.UTF_8))) {
                String line;
                for (int i = 0; (line = br.readLine()) != null && i < limit; i++) {
                    apply.accept(line);
                }
            }
        }
        h[0] = fnv1a64Bytes(cache.order());
        h[0] = fnv1a64U64(h[0], hits[0]);
        h[0] = fnv1a64U64(h[0], evictions[0]);
        System.out.printf(
                "RESULT version=1 program=11-lru-cache-sim mode=%s ops=%d hits=%d evictions=%d checksum=%016x%n",
                mode, limit, hits[0], evictions[0], h[0]);
    }
}
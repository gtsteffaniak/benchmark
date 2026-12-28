import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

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

    static long umul64(long a, long b) {
        long aLo = a & 0xffffffffL;
        long aHi = a >>> 32;
        long bLo = b & 0xffffffffL;
        long bHi = b >>> 32;
        long loLo = aLo * bLo;
        long hiLo = aHi * bLo + (loLo >>> 32);
        long loHi = aLo * bHi + (hiLo & 0xffffffffL);
        long hiHi = aHi * bHi + (hiLo >>> 32) + (loHi >>> 32);
        return (loLo & 0xffffffffL) | (loHi << 32);
    }

    static List<Long> gen(int n) {
        long x = 0xdeadbeefL;
        List<Long> arr = new ArrayList<>(n);
        for (int i = 0; i < n; i++) {
            x = umul64(x, 6364136223846793005L) + 1L;
            arr.add(x);
        }
        return arr;
    }

    static List<Long> merge(List<Long> a, List<Long> b) {
        List<Long> out = new ArrayList<>(a.size() + b.size());
        int i = 0, j = 0;
        while (i < a.size() && j < b.size()) {
            if (Long.compareUnsigned(a.get(i), b.get(j)) <= 0) out.add(a.get(i++));
            else out.add(b.get(j++));
        }
        while (i < a.size()) out.add(a.get(i++));
        while (j < b.size()) out.add(b.get(j++));
        return out;
    }

    public static void main(String[] args) throws Exception {
        String mode = "verify";
        for (String a : args) {
            if (a.startsWith("--mode=")) mode = a.substring(7);
        }
        if (!mode.equals("verify") && !mode.equals("bench")) mode = "verify";
        int n = mode.equals("bench") ? 5000000 : 100000;
        int w = 4;
        List<Long> data = gen(n);
        int step = (n + w - 1) / w;
        List<List<Long>> parts = new ArrayList<>();
        for (int i = 0; i < n; i += step) {
            int end = Math.min(n, i + step);
            parts.add(new ArrayList<>(data.subList(i, end)));
        }
        ExecutorService pool = Executors.newFixedThreadPool(parts.size());
        CountDownLatch latch = new CountDownLatch(parts.size());
        for (List<Long> part : parts) {
            pool.submit(() -> {
                try {
                    part.sort(Long::compareUnsigned);
                } finally {
                    latch.countDown();
                }
            });
        }
        latch.await();
        pool.shutdown();
        List<List<Long>> cur = parts;
        while (cur.size() > 1) {
            List<List<Long>> nxt = new ArrayList<>();
            for (int i = 0; i < cur.size(); i += 2) {
                if (i + 1 < cur.size()) nxt.add(merge(cur.get(i), cur.get(i + 1)));
                else nxt.add(cur.get(i));
            }
            cur = nxt;
        }
        List<Long> sorted = cur.get(0);
        for (int k = 1; k < sorted.size(); k++) {
            if (Long.compareUnsigned(sorted.get(k - 1), sorted.get(k)) > 0) System.exit(2);
        }
        long h = FNV_OFFSET;
        int stride = Math.max(1, sorted.size() / 1000);
        for (int i = 0; i < sorted.size(); i += stride) h = fnv1a64U64(h, sorted.get(i));
        h = fnv1a64U64(h, sorted.size());
        System.out.printf(
                "RESULT version=1 program=14-parallel-merge-sort mode=%s count=%d workers=%d checksum=%016x%n", mode, n, w, h);
    }
}
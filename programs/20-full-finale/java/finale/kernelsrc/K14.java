package finale.kernelsrc;

import finale.Fnv;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;

/** 14-parallel-merge-sort */
public final class K14 {
    private K14() {}

    private static void sortUnsigned(long[] a) {
        for (int i = 0; i < a.length; i++) a[i] ^= Long.MIN_VALUE;
        Arrays.sort(a);
        for (int i = 0; i < a.length; i++) a[i] ^= Long.MIN_VALUE;
    }

    private static long[] merge(long[] a, long[] b) {
        long[] out = new long[a.length + b.length];
        int i = 0, j = 0, k = 0;
        while (i < a.length && j < b.length) {
            out[k++] = Long.compareUnsigned(a[i], b[j]) <= 0 ? a[i++] : b[j++];
        }
        System.arraycopy(a, i, out, k, a.length - i);
        System.arraycopy(b, j, out, k + a.length - i, b.length - j);
        return out;
    }

    public static long checksum() {
        int n = Support.workload("count", 100_000);
        int workers = Support.workload("workers", 4);
        long[] data = new long[n];
        long x = 0xdeadbeefL;
        for (int i = 0; i < n; i++) {
            x = x * 6364136223846793005L + 1;
            data[i] = x;
        }

        int step = (n + workers - 1) / workers;
        List<long[]> parts = new ArrayList<>(workers);
        List<Thread> threads = new ArrayList<>(workers);
        for (int i = 0; i < n; i += step) {
            long[] part = Arrays.copyOfRange(data, i, Math.min(n, i + step));
            parts.add(part);
            Thread t = new Thread(() -> sortUnsigned(part));
            t.start();
            threads.add(t);
        }
        Support.join(threads);

        while (parts.size() > 1) {
            List<long[]> next = new ArrayList<>();
            for (int i = 0; i < parts.size(); i += 2) {
                next.add(i + 1 < parts.size() ? merge(parts.get(i), parts.get(i + 1)) : parts.get(i));
            }
            parts = next;
        }
        long[] sorted = parts.get(0);
        for (int i = 1; i < sorted.length; i++) {
            if (Long.compareUnsigned(sorted[i - 1], sorted[i]) > 0) throw new IllegalStateException("unsorted");
        }
        long h = Fnv.OFFSET;
        int stride = Math.max(1, sorted.length / 1000);
        for (int i = 0; i < sorted.length; i += stride) h = Fnv.u64(h, sorted[i]);
        return Fnv.u64(h, sorted.length);
    }
}

package finale.kernelsrc;

import finale.Fnv;
import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.concurrent.locks.LockSupport;

/** 15-atomic-ring-contention */
public final class K15 {
    private static final long BACKOFF_NANOS = 10_000;

    private K15() {}

    private static final class Ring {
        private final int capacity;
        private final ArrayDeque<Integer> data = new ArrayDeque<>();

        Ring(int capacity) {
            this.capacity = capacity;
        }

        synchronized boolean tryPush(int v) {
            if (data.size() >= capacity) return false;
            data.add(v);
            return true;
        }

        synchronized Integer tryPop() {
            return data.poll();
        }
    }

    public static long checksum() {
        int transfers = Support.workload("transfers", 100_000);
        int producers = Support.workload("producers", 2);
        int consumers = Support.workload("consumers", 2);
        Ring ring = new Ring(Support.workload("capacity", 1024));
        int[] collected = new int[transfers];
        List<Thread> threads = new ArrayList<>(producers + consumers);
        for (int p = 0; p < producers; p++) {
            int n = transfers / producers + (p < transfers % producers ? 1 : 0);
            threads.add(new Thread(() -> {
                for (int i = 0; i < n; i++) {
                    while (!ring.tryPush(i * 17 + 3)) LockSupport.parkNanos(BACKOFF_NANOS);
                }
            }));
        }
        int offset = 0;
        for (int c = 0; c < consumers; c++) {
            int n = transfers / consumers + (c < transfers % consumers ? 1 : 0);
            int base = offset;
            offset += n;
            threads.add(new Thread(() -> {
                for (int got = 0; got < n; ) {
                    Integer item = ring.tryPop();
                    if (item == null) LockSupport.parkNanos(BACKOFF_NANOS);
                    else collected[base + got++] = item;
                }
            }));
        }
        threads.forEach(Thread::start);
        Support.join(threads);

        Arrays.sort(collected);
        long h = Fnv.OFFSET;
        for (int item : collected) h = Fnv.u64(h, item & 0xffffffffL);
        return h;
    }
}

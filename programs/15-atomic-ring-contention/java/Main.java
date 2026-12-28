import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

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

    static class Ring {
        final int cap;
        final List<Integer> data = new ArrayList<>();

        Ring(int cap) {
            this.cap = cap;
        }

        synchronized boolean tryPush(int v) {
            if (data.size() >= cap) return false;
            data.add(v);
            return true;
        }

        synchronized Integer tryPop() {
            if (data.isEmpty()) return null;
            return data.remove(0);
        }
    }

    public static void main(String[] args) throws Exception {
        String mode = "verify";
        for (String a : args) {
            if (a.startsWith("--mode=")) mode = a.substring(7);
        }
        if (!mode.equals("verify") && !mode.equals("bench")) mode = "verify";
        int transfers = mode.equals("bench") ? 5000000 : 100000;
        int producers = mode.equals("bench") ? 4 : 2;
        int consumers = mode.equals("bench") ? 4 : 2;
        int capacity = mode.equals("bench") ? 4096 : 1024;
        Ring ring = new Ring(capacity);
        List<Integer> collected = Collections.synchronizedList(new ArrayList<>());
        List<Thread> threads = new ArrayList<>();
        for (int pi = 0; pi < producers; pi++) {
            int n = transfers / producers + (pi < transfers % producers ? 1 : 0);
            threads.add(new Thread(() -> {
                for (int i = 0; i < n; i++) {
                    int val = i * 17 + 3;
                    while (!ring.tryPush(val)) {
                        try {
                            Thread.sleep(0, 10000);
                        } catch (InterruptedException e) {
                            Thread.currentThread().interrupt();
                            return;
                        }
                    }
                }
            }));
        }
        for (int ci = 0; ci < consumers; ci++) {
            int n = transfers / consumers + (ci < transfers % consumers ? 1 : 0);
            threads.add(new Thread(() -> {
                int got = 0;
                while (got < n) {
                    Integer item = ring.tryPop();
                    if (item != null) {
                        got++;
                        collected.add(item);
                    } else {
                        try {
                            Thread.sleep(0, 10000);
                        } catch (InterruptedException e) {
                            Thread.currentThread().interrupt();
                            return;
                        }
                    }
                }
            }));
        }
        for (Thread t : threads) {
            t.start();
        }
        for (Thread t : threads) {
            t.join();
        }
        List<Integer> sorted = new ArrayList<>(collected);
        Collections.sort(sorted);
        long h = FNV_OFFSET;
        for (int item : sorted) h = fnv1a64U64(h, item & 0xffffffffL);
        System.out.printf(
                "RESULT version=1 program=15-atomic-ring-contention mode=%s transfers=%d producers=%d consumers=%d checksum=%016x%n",
                mode, transfers, producers, consumers, h);
    }
}
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.ArrayBlockingQueue;
import java.util.concurrent.BlockingQueue;
import java.util.concurrent.atomic.AtomicBoolean;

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

    static int work(int x) {
        int v = x;
        v = (v * 1103515245 + 12345) & 0x7fffffff;
        v ^= v >>> 16;
        return v;
    }

    static class Job {
        final int idx, val;

        Job(int idx, int val) {
            this.idx = idx;
            this.val = val;
        }
    }

    public static void main(String[] args) throws Exception {
        String mode = "verify";
        for (String a : args) {
            if (a.startsWith("--mode=")) mode = a.substring(7);
        }
        if (!mode.equals("verify") && !mode.equals("bench")) mode = "verify";
        int n = mode.equals("bench") ? 200000 : 10000;
        int workersN = 4;
        int qsize = 64;
        int[] out = new int[n];
        BlockingQueue<Job> jobs = new ArrayBlockingQueue<>(qsize);
        AtomicBoolean closed = new AtomicBoolean(false);
        List<Thread> workers = new ArrayList<>();
        for (int w = 0; w < workersN; w++) {
            Thread t = new Thread(() -> {
                try {
                    while (true) {
                        Job job = jobs.poll();
                        if (job == null) {
                            if (closed.get()) return;
                            Thread.sleep(0, 1000);
                            continue;
                        }
                        int r = work(job.val);
                        synchronized (out) {
                            out[job.idx] = r;
                        }
                    }
                } catch (InterruptedException e) {
                    Thread.currentThread().interrupt();
                }
            });
            t.start();
            workers.add(t);
        }
        for (int i = 0; i < n; i++) {
            jobs.put(new Job(i, i * 31 + 7));
        }
        closed.set(true);
        for (Thread t : workers) t.join();
        for (int i = 0; i < n; i++) {
            if (out[i] != work(i * 31 + 7)) System.exit(2);
        }
        long h = FNV_OFFSET;
        for (int v : out) h = fnv1a64U64(h, v & 0xffffffffL);
        System.out.printf(
                "RESULT version=1 program=12-worker-pool-pipeline mode=%s items=%d workers=%d checksum=%016x%n",
                mode, n, workersN, h);
    }
}
package finale.kernelsrc;

import finale.Fnv;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.ArrayBlockingQueue;
import java.util.concurrent.BlockingQueue;

/** 12-worker-pool-pipeline */
public final class K12 {
    private record Job(int idx, int val) {}

    private static final Job STOP = new Job(-1, 0);

    private K12() {}

    private static int work(int x) {
        int v = (x * 1103515245 + 12345) & 0x7fffffff;
        return v ^ (v >>> 16);
    }

    public static long checksum() {
        int n = Support.workload("items", 10_000);
        int workers = Support.workload("workers", 4);
        BlockingQueue<Job> jobs = new ArrayBlockingQueue<>(Support.workload("queue", 64));
        int[] out = new int[n];
        List<Thread> threads = new ArrayList<>(workers);
        for (int w = 0; w < workers; w++) {
            Thread t = new Thread(() -> {
                try {
                    for (Job job = jobs.take(); job != STOP; job = jobs.take()) {
                        out[job.idx()] = work(job.val());
                    }
                } catch (InterruptedException e) {
                    Thread.currentThread().interrupt();
                }
            });
            t.start();
            threads.add(t);
        }
        try {
            for (int i = 0; i < n; i++) jobs.put(new Job(i, i * 31 + 7));
            for (int w = 0; w < workers; w++) jobs.put(STOP);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            throw new IllegalStateException(e);
        }
        Support.join(threads);

        long h = Fnv.OFFSET;
        for (int i = 0; i < n; i++) {
            if (out[i] != work(i * 31 + 7)) throw new IllegalStateException("pipeline result mismatch");
            h = Fnv.u64(h, out[i] & 0xffffffffL);
        }
        return h;
    }
}

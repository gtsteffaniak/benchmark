package finale;

import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.atomic.AtomicInteger;

public final class WorkerPool {
    public static final class Result {
        public final int id;
        public final long hash;
        public Result(int id, long hash) {
            this.id = id;
            this.hash = hash;
        }
    }

    public interface Job {
        Result run();
    }

    private final int workers;

    public WorkerPool(int workers) {
        this.workers = workers < 1 ? 1 : workers;
    }

    public List<Result> run(List<Job> jobs) throws InterruptedException {
        List<Result> out = new ArrayList<>();
        if (jobs.isEmpty()) return out;
        AtomicInteger next = new AtomicInteger(0);
        Thread[] threads = new Thread[workers];
        for (int w = 0; w < workers; w++) {
            threads[w] = new Thread(() -> {
                while (true) {
                    int i = next.getAndIncrement();
                    if (i >= jobs.size()) return;
                    Result r = jobs.get(i).run();
                    synchronized (out) {
                        out.add(r);
                    }
                }
            });
            threads[w].start();
        }
        for (Thread t : threads) t.join();
        return out;
    }
}

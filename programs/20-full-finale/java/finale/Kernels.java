package finale;

import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;

public final class Kernels {
    private Kernels() {}

    private static long invoke(int id) {
        return KernelRunner.run(id);
    }

    public static List<WorkerPool.Job> catalog(Engine db, Scheduler sched) {
        List<WorkerPool.Job> jobs = new ArrayList<>();
        for (int i = 1; i <= 19; i++) {
            final int id = i;
            sched.enqueue(id);
            jobs.add(() -> {
                long h = invoke(id);
                db.record(id, h);
                return new WorkerPool.Result(id, h);
            });
        }
        return jobs;
    }

    public static long fold(List<WorkerPool.Result> results) {
        results.sort(Comparator.comparingInt(r -> r.id));
        long h = Fnv.OFFSET;
        for (WorkerPool.Result r : results) {
            h = Fnv.u64(h, r.id);
            h = Fnv.u64(h, r.hash);
        }
        return h;
    }
}

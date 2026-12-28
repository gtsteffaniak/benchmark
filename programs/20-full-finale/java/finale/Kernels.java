package finale;

import finale.kernelsrc.K01;
import finale.kernelsrc.K02;
import finale.kernelsrc.K03;
import finale.kernelsrc.K04;
import finale.kernelsrc.K05;
import finale.kernelsrc.K06;
import finale.kernelsrc.K07;
import finale.kernelsrc.K08;
import finale.kernelsrc.K09;
import finale.kernelsrc.K10;
import finale.kernelsrc.K11;
import finale.kernelsrc.K12;
import finale.kernelsrc.K13;
import finale.kernelsrc.K14;
import finale.kernelsrc.K15;
import finale.kernelsrc.K16;
import finale.kernelsrc.K17;
import finale.kernelsrc.K18;
import finale.kernelsrc.K19;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;
import java.util.function.LongSupplier;

public final class Kernels {
    private static final List<LongSupplier> CHECKSUMS = List.of(
            K01::checksum, K02::checksum, K03::checksum, K04::checksum, K05::checksum,
            K06::checksum, K07::checksum, K08::checksum, K09::checksum, K10::checksum,
            K11::checksum, K12::checksum, K13::checksum, K14::checksum, K15::checksum,
            K16::checksum, K17::checksum, K18::checksum, K19::checksum);

    private Kernels() {}

    public static List<WorkerPool.Job> catalog(Engine db, Scheduler sched) {
        List<WorkerPool.Job> jobs = new ArrayList<>();
        for (int i = 0; i < CHECKSUMS.size(); i++) {
            final int id = i + 1;
            final LongSupplier checksum = CHECKSUMS.get(i);
            sched.enqueue(id);
            jobs.add(() -> {
                long h = checksum.getAsLong();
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

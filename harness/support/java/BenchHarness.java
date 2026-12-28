import java.util.Arrays;

/** In-process JVM warmup timing (harness reads BENCH_WALL_NS on stderr). */
public final class BenchHarness {
    private static final ThreadLocal<Boolean> SILENT = ThreadLocal.withInitial(() -> false);

    private BenchHarness() {}

    public static boolean isSilent() {
        return SILENT.get();
    }

    public static void setSilent(boolean v) {
        SILENT.set(v);
    }

    public static void runWarmMeasured(Runnable workload) {
        if (!"1".equals(System.getenv("BENCH_JAVA_WARM"))) {
            workload.run();
            return;
        }
        for (int i = 0; i < 10; i++) {
            setSilent(true);
            try {
                workload.run();
            } finally {
                setSilent(false);
            }
        }
        long[] samples = new long[5];
        for (int i = 0; i < samples.length; i++) {
            setSilent(true);
            long t0 = System.nanoTime();
            try {
                workload.run();
            } finally {
                setSilent(false);
            }
            samples[i] = System.nanoTime() - t0;
        }
        System.err.println("BENCH_WALL_NS=" + median(samples));
        workload.run();
    }

    static long median(long[] v) {
        long[] c = v.clone();
        Arrays.sort(c);
        return c[c.length / 2];
    }
}
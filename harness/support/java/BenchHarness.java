/** In-process warmup + steady-state timing for JVM verify runs (harness reads BENCH_WALL_NS on stderr). */
public final class BenchHarness {
    private BenchHarness() {}

    public static void runWarm(String[] args, Runnable workload) {
        if (!"1".equals(System.getenv("BENCH_JAVA_WARM"))) {
            workload.run();
            return;
        }
        for (int i = 0; i < 8; i++) {
            workload.run();
        }
        long[] samples = new long[5];
        for (int i = 0; i < samples.length; i++) {
            long t0 = System.nanoTime();
            workload.run();
            samples[i] = System.nanoTime() - t0;
        }
        System.err.println("BENCH_WALL_NS=" + median(samples));
        workload.run();
    }

    static long median(long[] v) {
        long[] c = v.clone();
        java.util.Arrays.sort(c);
        return c[c.length / 2];
    }
}
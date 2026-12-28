package finale.kernelsrc;

/** 01-hello-startup */
public final class K01 {
    private K01() {}

    public static long checksum() {
        return Support.fnv(Support.workload("greeting", "benchmark-hello-v1"));
    }
}

import finale.Compute;
import finale.Service;

public class Main {
    public static void main(String[] args) throws Exception {
        Service.Config cfg = Service.parseConfig(args);
        Compute.warmMatrix(32);
        Service.Outcome out = Service.run(cfg);
        System.out.printf(
                "RESULT version=1 program=20-full-finale mode=%s jobs=%d workers=%d stages=%d checksum=%016x%n",
                cfg.mode, out.jobs, out.workers, out.stages, out.checksum);
    }
}

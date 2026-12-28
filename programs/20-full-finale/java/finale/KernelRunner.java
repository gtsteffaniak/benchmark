package finale;

import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

final class KernelRunner {
    private static final String[] SLUGS = {
        "01-hello-startup", "02-cli-arg-parser", "03-binary-trees", "04-primes-sieve", "05-nbody",
        "06-matrix-mul", "07-graph-dijkstra", "08-json-parse-gen", "09-csv-aggregation", "10-log-scan",
        "11-lru-cache-sim", "12-worker-pool-pipeline", "13-concurrent-http-server", "14-parallel-merge-sort",
        "15-atomic-ring-contention", "16-file-indexer-search", "17-lz77-compress", "18-mini-kv-engine",
        "19-complex-json"
    };

    private static final Pattern CHECKSUM =
            Pattern.compile("(?:checksum|[A-Za-z0-9_]*_checksum)=([0-9a-fA-F]{16})");

    private KernelRunner() {}

    static long run(int id) {
        try {
            return runSlug(SLUGS[id - 1]);
        } catch (Exception e) {
            throw new RuntimeException(e);
        }
    }

    private static long runSlug(String slug) throws Exception {
        Path cwd = Path.of(".").toAbsolutePath().normalize();
        Path programs = cwd.resolve("../..").normalize();
        Path javaDir = programs.resolve(slug).resolve("java");
        Path scratch = cwd.resolve("../../../.scratch/finale-kernels/java").normalize();
        Files.createDirectories(scratch);
        Path classes = scratch.resolve(slug.replace('-', '_'));
        Path mainClass = javaDir.resolve("Main.java");
        if (!Files.exists(classes.resolve("Main.class"))) {
            Files.createDirectories(classes);
            ProcessBuilder comp =
                    new ProcessBuilder("javac", "-d", classes.toString(), mainClass.toString());
            comp.directory(javaDir.toFile());
            Process cp = comp.start();
            if (cp.waitFor() != 0) throw new RuntimeException("javac failed for " + slug);
        }
        ProcessBuilder run = new ProcessBuilder("java", "-cp", classes.toString(), "Main", "--mode=verify");
        run.directory(javaDir.toFile());
        Process p = run.start();
        StringBuilder out = new StringBuilder();
        try (BufferedReader br = new BufferedReader(new InputStreamReader(p.getInputStream()))) {
            String line;
            while ((line = br.readLine()) != null) out.append(line).append('\n');
        }
        if (p.waitFor() != 0) throw new RuntimeException("run failed for " + slug);
        Matcher m = CHECKSUM.matcher(out.toString());
        long last = 0;
        while (m.find()) last = Long.parseUnsignedLong(m.group(1), 16);
        if (last == 0) throw new RuntimeException("no checksum for " + slug);
        return last;
    }
}
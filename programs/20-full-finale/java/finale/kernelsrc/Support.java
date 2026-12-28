package finale.kernelsrc;

import finale.Fnv;
import java.io.IOException;
import java.io.UncheckedIOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;

final class Support {
    private Support() {}

    static long fnv(byte[] data) {
        return fnv(Fnv.OFFSET, data);
    }

    static long fnv(long h, byte[] data) {
        for (byte b : data) {
            h ^= b & 0xffL;
            h *= Fnv.PRIME;
        }
        return h;
    }

    static long fnv(String s) {
        return fnv(s.getBytes(StandardCharsets.UTF_8));
    }

    private static Json override(String key) {
        String raw = System.getenv("BENCH_WORKLOAD");
        if (raw == null || raw.isEmpty()) return null;
        Json root = Json.parse(raw);
        return root == null || root.type != Json.Type.OBJ ? null : root.obj.get(key);
    }

    static int workload(String key, int def) {
        Json v = override(key);
        return v != null && v.type == Json.Type.NUM ? (int) v.num : def;
    }

    static String workload(String key, String def) {
        Json v = override(key);
        return v != null && v.type == Json.Type.STR ? v.str : def;
    }

    static Path fixture(String def) {
        String env = System.getenv("BENCH_FIXTURE");
        return Path.of(env == null || env.isEmpty() ? def : env);
    }

    static String read(Path path) {
        try {
            return Files.readString(path, StandardCharsets.UTF_8);
        } catch (IOException e) {
            throw new UncheckedIOException(e);
        }
    }

    static List<String> lines(Path path) {
        try {
            return Files.readAllLines(path, StandardCharsets.UTF_8);
        } catch (IOException e) {
            throw new UncheckedIOException(e);
        }
    }

    static String[] fields(String line) {
        String trimmed = line.trim();
        return trimmed.isEmpty() ? new String[0] : trimmed.split("\\s+");
    }

    static void join(List<Thread> threads) {
        try {
            for (Thread t : threads) t.join();
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            throw new IllegalStateException(e);
        }
    }
}

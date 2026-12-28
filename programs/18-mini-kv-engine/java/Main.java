import java.io.BufferedReader;
import java.io.FileInputStream;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.Collections;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

public class Main {
    static final long FNV_OFFSET = 0xcbf29ce484222325L;
    static final long FNV_PRIME = 0x100000001b3L;

    static long fnv1a64U64(long h, long x) {
        h ^= x;
        for (int shift = 0; shift < 64; shift += 8) {
            h ^= (x >>> shift) & 0xffL;
            h *= FNV_PRIME;
        }
        return h;
    }

    static long fnv1a64Bytes(String s) {
        long h = FNV_OFFSET;
        byte[] data = s.getBytes(StandardCharsets.UTF_8);
        for (byte b : data) {
            h ^= (b & 0xffL);
            h *= FNV_PRIME;
        }
        return h;
    }

    public static void main(String[] args) throws Exception {
        String mode = "verify";
        String fixture = System.getenv("BENCH_FIXTURE");
        if (fixture == null) fixture = "";
        for (String a : args) {
            if (a.startsWith("--mode=")) mode = a.substring(7);
            else if (!a.isEmpty() && a.charAt(0) != '-' && fixture.isEmpty()) fixture = a;
        }
        if (!mode.equals("verify") && !mode.equals("bench")) mode = "verify";
        int limit = mode.equals("bench") ? 500000 : 10000;
        if (fixture.isEmpty()) {
            fixture = mode.equals("verify") ? "../fixtures/wal-tiny.txt" : "../fixtures/wal-full.txt";
        }
        Map<String, String> store = new HashMap<>();
        long h = FNV_OFFSET;
        try (BufferedReader br = new BufferedReader(new InputStreamReader(new FileInputStream(fixture), StandardCharsets.UTF_8))) {
            String line;
            for (int i = 0; (line = br.readLine()) != null && i < limit; i++) {
                String[] parts = line.trim().split("\\s+");
                if (parts.length == 0) continue;
                switch (parts[0]) {
                    case "PUT" -> {
                        if (parts.length >= 3) store.put(parts[1], parts[2]);
                    }
                    case "GET" -> {
                        if (parts.length >= 2) {
                            String val = store.getOrDefault(parts[1], "");
                            h = fnv1a64Bytes(val);
                        }
                    }
                    case "DEL" -> {
                        if (parts.length >= 2) store.remove(parts[1]);
                    }
                    default -> {
                    }
                }
            }
        }
        if (store.size() > 1024) {
            List<String> keys = new ArrayList<>(store.keySet());
            Collections.sort(keys);
            for (int j = 0; j < keys.size() - 512; j++) store.remove(keys.get(j));
        }
        List<String> keys = new ArrayList<>(store.keySet());
        Collections.sort(keys);
        String order = String.join(",", keys);
        h = fnv1a64Bytes(order);
        h = fnv1a64U64(h, store.size());
        System.out.printf(
                "RESULT version=1 program=18-mini-kv-engine mode=%s ops=%d keys=%d checksum=%016x%n",
                mode, limit, store.size(), h);
    }
}
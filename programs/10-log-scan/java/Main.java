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
            long b = (x >>> shift) & 0xffL;
            h ^= b;
            h *= FNV_PRIME;
        }
        return h;
    }

    static long fnv1a64BytesReset(String s) {
        long h = FNV_OFFSET;
        byte[] data = s.getBytes(StandardCharsets.UTF_8);
        for (byte b : data) {
            h ^= (b & 0xffL);
            h *= FNV_PRIME;
        }
        return h;
    }

    static Long workloadLong(String key) {
        String raw = System.getenv("BENCH_WORKLOAD");
        if (raw == null || raw.isEmpty()) return null;
        String pat = "\"" + key + "\"";
        int idx = raw.indexOf(pat);
        if (idx < 0) return null;
        int i = idx + pat.length();
        while (i < raw.length() && (raw.charAt(i) == ' ' || raw.charAt(i) == '\t')) i++;
        if (i >= raw.length() || raw.charAt(i) != ':') return null;
        i++;
        while (i < raw.length() && (raw.charAt(i) == ' ' || raw.charAt(i) == '\t')) i++;
        int start = i;
        while (i < raw.length() && Character.isDigit(raw.charAt(i))) i++;
        if (i == start) return null;
        return Long.parseLong(raw.substring(start, i));
    }

    static int p95(List<Integer> samples) {
        if (samples.isEmpty()) return 0;
        List<Integer> s = new ArrayList<>(samples);
        Collections.sort(s);
        int n = s.size();
        int k = Math.max(1, (95 * n + 99) / 100);
        return s.get(k - 1);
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
        int limit = mode.equals("bench") ? 200000 : 5000;
        int topk = 10;
        boolean useBenchGen = mode.equals("bench") && fixture.isEmpty();
        if (fixture.isEmpty() && mode.equals("verify")) fixture = "../fixtures/access-tiny.log";
        Long wlLines = workloadLong("lines");
        if (wlLines != null) limit = wlLines.intValue();
        Long wlTopk = workloadLong("topk");
        if (wlTopk != null) topk = wlTopk.intValue();

        List<Integer> lats = new ArrayList<>();
        Map<String, Integer> counts = new HashMap<>();
        int status200 = 0;
        String[] methods = {"GET", "POST", "PUT", "DELETE"};
        if (useBenchGen) {
            for (int i = 0; i < limit; i++) {
                int r = i % 20;
                int v = r == 17 ? 0 : (r > 17 ? r - 17 : r);
                int status = i % 17 == 0 ? 404 : 200;
                String line = String.format(
                        "2024-06-01T12:00:%02dZ %s /api/v%d/item/%d %d %d %d",
                        i % 60, methods[i % 4], v, r, status, 1024 + (i % 200), (11 + 37 * i) % 500);
                String[] parts = line.split("\\s+");
                String path = parts[2];
                int st = Integer.parseInt(parts[3]);
                int lat = Integer.parseInt(parts[5]);
                lats.add(lat);
                if (st == 200) status200++;
                counts.put(path, counts.getOrDefault(path, 0) + 1);
            }
        } else {
            try (BufferedReader br = new BufferedReader(new InputStreamReader(new FileInputStream(fixture), StandardCharsets.UTF_8))) {
                String line;
                for (int i = 0; (line = br.readLine()) != null && i < limit; i++) {
                    String[] parts = line.trim().split("\\s+");
                    if (parts.length < 6) continue;
                    String path = parts[2];
                    int status = Integer.parseInt(parts[3]);
                    int lat = Integer.parseInt(parts[5]);
                    lats.add(lat);
                    if (status == 200) status200++;
                    counts.put(path, counts.getOrDefault(path, 0) + 1);
                }
            }
        }
        List<Map.Entry<String, Integer>> top = new ArrayList<>(counts.entrySet());
        top.sort((a, b) -> {
            int c = b.getValue().compareTo(a.getValue());
            return c != 0 ? c : a.getKey().compareTo(b.getKey());
        });
        if (top.size() > topk) top = top.subList(0, topk);

        int p95v = p95(lats);
        long h = FNV_OFFSET;
        h = fnv1a64U64(h, lats.size());
        h = fnv1a64U64(h, status200);
        h = fnv1a64U64(h, p95v);
        for (Map.Entry<String, Integer> e : top) {
            h = fnv1a64BytesReset(e.getKey());
            h = fnv1a64U64(h, e.getValue());
        }
        System.out.printf(
                "RESULT version=1 program=10-log-scan mode=%s lines=%d status200=%d p95_ms=%d checksum=%016x%n",
                mode, lats.size(), status200, p95v, h);
    }
}
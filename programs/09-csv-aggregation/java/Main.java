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

    static long fnv1a64Str(long h, String s) {
        byte[] data = s.getBytes(StandardCharsets.UTF_8);
        for (byte b : data) {
            h ^= (b & 0xffL);
            h *= FNV_PRIME;
        }
        return h;
    }

    static List<String> parseCsvLine(String line) {
        List<String> fields = new ArrayList<>();
        StringBuilder cur = new StringBuilder();
        boolean inQuotes = false;
        for (int i = 0; i < line.length(); i++) {
            char c = line.charAt(i);
            if (inQuotes) {
                if (c == '"') {
                    if (i + 1 < line.length() && line.charAt(i + 1) == '"') {
                        cur.append('"');
                        i++;
                    } else {
                        inQuotes = false;
                    }
                } else {
                    cur.append(c);
                }
            } else if (c == '"') {
                inQuotes = true;
            } else if (c == ',') {
                fields.add(cur.toString());
                cur.setLength(0);
            } else {
                cur.append(c);
            }
        }
        fields.add(cur.toString());
        return fields;
    }

    public static void main(String[] args) {
        String mode = "verify";
        String fixture = System.getenv("BENCH_FIXTURE");
        if (fixture == null) fixture = "";
        for (String a : args) {
            if (a.startsWith("--mode=")) mode = a.substring(7);
            else if (!a.isEmpty() && a.charAt(0) != '-' && fixture.isEmpty()) fixture = a;
        }
        if (!mode.equals("verify") && !mode.equals("bench")) mode = "verify";
        if (fixture.isEmpty()) fixture = mode.equals("verify") ? "../fixtures/data-tiny.csv" : "../fixtures/data-full.csv";
        String wl = System.getenv("BENCH_WORKLOAD");
        if (wl != null) {
            // accepted for harness compatibility; aggregation defaults are fixture-driven
        }

        Map<String, Long> sums = new HashMap<>();
        Map<String, Long> counts = new HashMap<>();
        int dataRows = 0;
        try (BufferedReader br = new BufferedReader(new InputStreamReader(new FileInputStream(fixture), StandardCharsets.UTF_8))) {
            String line;
            boolean first = true;
            while ((line = br.readLine()) != null) {
                if (first) { first = false; continue; }
                if (line.isEmpty()) continue;
                List<String> row = parseCsvLine(line);
                if (row.size() < 2) continue;
                dataRows++;
                String cat = row.get(0);
                long val = 0;
                try { val = Long.parseLong(row.get(1)); } catch (NumberFormatException e) { val = 0; }
                sums.put(cat, sums.getOrDefault(cat, 0L) + val);
                counts.put(cat, counts.getOrDefault(cat, 0L) + 1L);
            }
        } catch (Exception e) {
            System.err.println("open: " + e.getMessage());
            System.exit(1);
        }
        List<String> keys = new ArrayList<>(sums.keySet());
        Collections.sort(keys);
        long h = FNV_OFFSET;
        for (String cat : keys) {
            h = fnv1a64Str(h, cat);
            h = fnv1a64U64(h, sums.get(cat));
            h = fnv1a64U64(h, counts.get(cat));
        }
        System.out.printf("RESULT version=1 program=09-csv-aggregation mode=%s rows=%d groups=%d checksum=%016x%n",
                mode, dataRows, keys.size(), h);
    }
}

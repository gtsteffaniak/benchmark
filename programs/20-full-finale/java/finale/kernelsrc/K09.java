package finale.kernelsrc;

import finale.Fnv;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;

/** 09-csv-aggregation */
public final class K09 {
    private K09() {}

    private static List<String> parseCsvLine(String line) {
        List<String> fields = new ArrayList<>();
        StringBuilder cur = new StringBuilder();
        boolean inQuotes = false;
        for (int i = 0; i < line.length(); i++) {
            char c = line.charAt(i);
            if (inQuotes) {
                if (c != '"') {
                    cur.append(c);
                } else if (i + 1 < line.length() && line.charAt(i + 1) == '"') {
                    cur.append('"');
                    i++;
                } else {
                    inQuotes = false;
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

    public static long checksum() {
        List<String> lines = Support.lines(Support.fixture("../../09-csv-aggregation/fixtures/data-tiny.csv"));
        List<String> header = parseCsvLine(lines.get(0));
        int catCol = header.indexOf("category");
        int valCol = header.indexOf("value");
        Map<String, long[]> groups = new HashMap<>();
        for (String line : lines.subList(1, lines.size())) {
            if (line.isEmpty()) continue;
            List<String> row = parseCsvLine(line);
            long[] sumCount = groups.computeIfAbsent(row.get(catCol), k -> new long[2]);
            sumCount[0] += Long.parseLong(row.get(valCol));
            sumCount[1]++;
        }
        long h = Fnv.OFFSET;
        for (Map.Entry<String, long[]> e : new TreeMap<>(groups).entrySet()) {
            h = Support.fnv(h, e.getKey().getBytes(StandardCharsets.UTF_8));
            h = Fnv.u64(h, e.getValue()[0]);
            h = Fnv.u64(h, e.getValue()[1]);
        }
        return h;
    }
}

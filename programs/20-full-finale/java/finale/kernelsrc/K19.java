package finale.kernelsrc;

import java.io.IOException;
import java.io.UncheckedIOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;
import java.util.TreeSet;

/** 19-complex-json */
public final class K19 {
    private static final String FIXTURES = "../../19-complex-json/fixtures";

    private record Item(String id, String category, boolean active, long value, List<String> tags, double score) {}

    private static final class Group {
        long count;
        long sumValue;
        long sumMilli;
        final TreeSet<String> tags = new TreeSet<>();
    }

    private K19() {}

    private static boolean is(Json v, Json.Type type) {
        return v != null && v.type == type;
    }

    private static void addRecord(Json m, List<Item> out) {
        if (!is(m, Json.Type.OBJ)) return;
        Json id = m.obj.get("id");
        Json category = m.obj.get("category");
        Json active = m.obj.get("active");
        Json value = m.obj.get("value");
        Json meta = m.obj.get("meta");
        Json score = m.obj.get("score");
        if (!is(id, Json.Type.STR) || !is(category, Json.Type.STR) || !is(active, Json.Type.BOOL)
                || !is(value, Json.Type.NUM) || !is(score, Json.Type.NUM)) return;
        if (meta != null && meta.type != Json.Type.OBJ) return;
        List<String> tags = new ArrayList<>();
        Json rawTags = m.obj.get("tags");
        if (is(rawTags, Json.Type.ARR)) {
            for (Json t : rawTags.arr) {
                if (t.type == Json.Type.STR) tags.add(t.str);
            }
        }
        out.add(new Item(id.str, category.str, active.b, (long) value.num, tags, score.num));
    }

    private static List<Item> load() {
        List<Item> out = new ArrayList<>();
        Json root = Json.parse(Support.read(Path.of(FIXTURES, "doc-verify.json")));
        if (!is(root, Json.Type.OBJ) || !is(root.obj.get("records"), Json.Type.ARR)) {
            throw new IllegalStateException("doc: missing records");
        }
        for (Json item : root.obj.get("records").arr) addRecord(item, out);
        for (String line : Support.lines(Path.of(FIXTURES, "stream-verify.jsonl"))) {
            if (line.isBlank()) continue;
            Json m = Json.parse(line.trim());
            if (m == null) throw new IllegalStateException("jsonl: parse line");
            addRecord(m, out);
        }
        return out;
    }

    private static long scoreMilli(double score) {
        return (long) (score * 10000.0 + (score >= 0 ? 0.5 : -0.5));
    }

    private static void escape(String s, StringBuilder out) {
        out.append('"');
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            switch (c) {
                case '"' -> out.append("\\\"");
                case '\\' -> out.append("\\\\");
                case '\n' -> out.append("\\n");
                case '\r' -> out.append("\\r");
                case '\t' -> out.append("\\t");
                default -> {
                    if (c < 0x20) out.append(String.format("\\u%04x", (int) c));
                    else out.append(c);
                }
            }
        }
        out.append('"');
    }

    /** Canonical JSON: object keys are written in sorted order. */
    private static String buildOutput(List<Item> records) {
        records.sort(Comparator.comparing(Item::id));
        Map<String, Group> groups = new TreeMap<>();
        int active = 0;
        for (Item r : records) {
            if (!r.active()) continue;
            active++;
            Group g = groups.computeIfAbsent(r.category(), k -> new Group());
            g.count++;
            g.sumValue += r.value() + 1;
            g.sumMilli += scoreMilli(r.score());
            g.tags.addAll(r.tags());
        }

        StringBuilder out = new StringBuilder();
        out.append("{\"active\":").append(active)
                .append(",\"docs\":").append(records.size())
                .append(",\"groups\":[");
        String sep = "";
        for (Map.Entry<String, Group> e : groups.entrySet()) {
            Group g = e.getValue();
            out.append(sep).append("{\"category\":");
            sep = ",";
            escape(e.getKey(), out);
            out.append(",\"count\":").append(g.count)
                    .append(",\"sum_milli\":").append(g.sumMilli)
                    .append(",\"sum_value\":").append(g.sumValue)
                    .append(",\"tags\":[");
            String tagSep = "";
            for (String tag : g.tags) {
                out.append(tagSep);
                tagSep = ",";
                escape(tag, out);
            }
            out.append("]}");
        }
        return out.append("]}").toString();
    }

    public static long checksum() {
        String encoded = buildOutput(load());
        Path outPath = Path.of(System.getProperty("java.io.tmpdir"), "complex-json-out.json");
        try {
            Files.writeString(outPath, encoded, StandardCharsets.UTF_8);
        } catch (IOException e) {
            throw new UncheckedIOException(e);
        }
        if (!Support.read(outPath).equals(encoded)) throw new IllegalStateException("round trip mismatch");
        return Support.fnv(encoded);
    }
}

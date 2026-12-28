import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.TreeSet;

public class Main {
    static final String PROGRAM = "19-complex-json";
    static final int VERSION = 1;
    static final long FNV_OFFSET = 0xcbf29ce484222325L;
    static final long FNV_PRIME = 0x100000001b3L;

    static long fnv1a64Bytes(byte[] data) {
        long h = FNV_OFFSET;
        for (byte b : data) {
            h ^= (b & 0xffL);
            h *= FNV_PRIME;
        }
        return h;
    }

    enum JType { NULL, BOOL, NUM, STR, ARR, OBJ }

    static class Json {
        JType type = JType.NULL;
        boolean b;
        double num;
        String str;
        List<Json> arr = new ArrayList<>();
        List<String> keys = new ArrayList<>();
        List<Json> vals = new ArrayList<>();
    }

    static class Parser {
        final String s;
        int i;
        Parser(String s) { this.s = s; }

        void skipWs() {
            while (i < s.length()) {
                char c = s.charAt(i);
                if (c != ' ' && c != '\t' && c != '\n' && c != '\r') break;
                i++;
            }
        }

        String parseString() {
            if (i >= s.length() || s.charAt(i) != '"') return null;
            i++;
            StringBuilder out = new StringBuilder();
            while (i < s.length()) {
                char c = s.charAt(i);
                if (c == '"') { i++; return out.toString(); }
                if (c == '\\') {
                    i++;
                    if (i >= s.length()) return null;
                    char e = s.charAt(i);
                    switch (e) {
                        case '"': out.append('"'); break;
                        case '\\': out.append('\\'); break;
                        case '/': out.append('/'); break;
                        case 'b': out.append('\b'); break;
                        case 'f': out.append('\f'); break;
                        case 'n': out.append('\n'); break;
                        case 'r': out.append('\r'); break;
                        case 't': out.append('\t'); break;
                        case 'u':
                            if (i + 4 >= s.length()) return null;
                            try {
                                int cp = Integer.parseInt(s.substring(i + 1, i + 5), 16);
                                out.append((char) cp);
                            } catch (NumberFormatException ex) {
                                return null;
                            }
                            i += 4;
                            break;
                        default: return null;
                    }
                    i++;
                    continue;
                }
                out.append(c);
                i++;
            }
            return null;
        }

        Json parseNumber() {
            int start = i;
            if (i < s.length() && s.charAt(i) == '-') i++;
            if (i >= s.length() || !Character.isDigit(s.charAt(i))) return null;
            if (s.charAt(i) == '0') i++;
            else while (i < s.length() && Character.isDigit(s.charAt(i))) i++;
            if (i < s.length() && s.charAt(i) == '.') {
                i++;
                if (i >= s.length() || !Character.isDigit(s.charAt(i))) return null;
                while (i < s.length() && Character.isDigit(s.charAt(i))) i++;
            }
            if (i < s.length() && (s.charAt(i) == 'e' || s.charAt(i) == 'E')) {
                i++;
                if (i < s.length() && (s.charAt(i) == '+' || s.charAt(i) == '-')) i++;
                if (i >= s.length() || !Character.isDigit(s.charAt(i))) return null;
                while (i < s.length() && Character.isDigit(s.charAt(i))) i++;
            }
            try {
                Json j = new Json();
                j.type = JType.NUM;
                j.num = Double.parseDouble(s.substring(start, i));
                return j;
            } catch (NumberFormatException e) {
                return null;
            }
        }

        Json parseValue() {
            skipWs();
            if (i >= s.length()) return null;
            char c = s.charAt(i);
            if (c == 'n') {
                if (s.startsWith("null", i)) { i += 4; Json j = new Json(); j.type = JType.NULL; return j; }
                return null;
            }
            if (c == 't') {
                if (s.startsWith("true", i)) { i += 4; Json j = new Json(); j.type = JType.BOOL; j.b = true; return j; }
                return null;
            }
            if (c == 'f') {
                if (s.startsWith("false", i)) { i += 5; Json j = new Json(); j.type = JType.BOOL; j.b = false; return j; }
                return null;
            }
            if (c == '"') {
                String str = parseString();
                if (str == null) return null;
                Json j = new Json();
                j.type = JType.STR;
                j.str = str;
                return j;
            }
            if (c == '[') {
                i++;
                Json j = new Json();
                j.type = JType.ARR;
                skipWs();
                if (i < s.length() && s.charAt(i) == ']') { i++; return j; }
                while (true) {
                    Json v = parseValue();
                    if (v == null) return null;
                    j.arr.add(v);
                    skipWs();
                    if (i < s.length() && s.charAt(i) == ',') { i++; continue; }
                    if (i < s.length() && s.charAt(i) == ']') { i++; return j; }
                    return null;
                }
            }
            if (c == '{') {
                i++;
                Json j = new Json();
                j.type = JType.OBJ;
                skipWs();
                if (i < s.length() && s.charAt(i) == '}') { i++; return j; }
                while (true) {
                    skipWs();
                    String key = parseString();
                    if (key == null) return null;
                    skipWs();
                    if (i >= s.length() || s.charAt(i) != ':') return null;
                    i++;
                    Json v = parseValue();
                    if (v == null) return null;
                    j.keys.add(key);
                    j.vals.add(v);
                    skipWs();
                    if (i < s.length() && s.charAt(i) == ',') { i++; continue; }
                    if (i < s.length() && s.charAt(i) == '}') { i++; return j; }
                    return null;
                }
            }
            if (c == '-' || Character.isDigit(c)) return parseNumber();
            return null;
        }
    }

    static class Record {
        String id;
        String category;
        boolean active;
        long value;
        List<String> tags = new ArrayList<>();
        double score;
    }

    static Json objField(Json o, String key) {
        if (o.type != JType.OBJ) return null;
        for (int i = 0; i < o.keys.size(); i++) {
            if (o.keys.get(i).equals(key)) return o.vals.get(i);
        }
        return null;
    }

    static Record parseRecord(Json m) {
        if (m.type != JType.OBJ) return null;
        Json jv = objField(m, "id");
        if (jv == null || jv.type != JType.STR) return null;
        Record r = new Record();
        r.id = jv.str;
        jv = objField(m, "category");
        if (jv == null || jv.type != JType.STR) return null;
        r.category = jv.str;
        jv = objField(m, "active");
        if (jv == null || jv.type != JType.BOOL) return null;
        r.active = jv.b;
        jv = objField(m, "value");
        if (jv == null || jv.type != JType.NUM) return null;
        r.value = (long) jv.num;
        jv = objField(m, "tags");
        if (jv != null) {
            if (jv.type != JType.ARR) return null;
            for (Json t : jv.arr) {
                if (t.type == JType.STR) r.tags.add(t.str);
            }
            r.tags.sort(Comparator.naturalOrder());
        }
        jv = objField(m, "meta");
        if (jv != null && jv.type != JType.OBJ) return null;
        jv = objField(m, "score");
        if (jv == null || jv.type != JType.NUM) return null;
        r.score = jv.num;
        return r;
    }

    static List<Record> loadDoc(String path) throws Exception {
        byte[] raw = Files.readAllBytes(Path.of(path));
        Parser p = new Parser(new String(raw, StandardCharsets.UTF_8));
        Json root = p.parseValue();
        if (root == null) throw new Exception("parse");
        Json recs = objField(root, "records");
        if (recs == null || recs.type != JType.ARR) throw new Exception("missing records");
        List<Record> out = new ArrayList<>();
        for (Json item : recs.arr) {
            Record r = parseRecord(item);
            if (r != null) out.add(r);
        }
        return out;
    }

    static List<Record> loadJsonl(String path) throws Exception {
        List<String> lines = Files.readAllLines(Path.of(path), StandardCharsets.UTF_8);
        List<Record> out = new ArrayList<>();
        for (String line : lines) {
            line = line.trim();
            if (line.isEmpty()) continue;
            Parser p = new Parser(line);
            Json m = p.parseValue();
            if (m == null) throw new Exception("parse line");
            Record r = parseRecord(m);
            if (r != null) out.add(r);
        }
        return out;
    }

    static String parseConfig(String[] args) {
        String mode = "verify";
        for (String a : args) {
            if (a.startsWith("--mode=")) mode = a.substring(7);
        }
        if (!mode.equals("verify") && !mode.equals("bench")) mode = "verify";
        return mode;
    }

    static String docName(String mode) {
        return mode.equals("bench") ? "doc-bench.json" : "doc-verify.json";
    }

    static String streamName(String mode) {
        return mode.equals("bench") ? "stream-bench.jsonl" : "stream-verify.jsonl";
    }

    static String reverseRunes(String s) {
        return new StringBuilder(s).reverse().toString();
    }

    static long scoreMilli(double score) {
        if (score >= 0) return (long) (score * 10000.0 + 0.5);
        return (long) (score * 10000.0 - 0.5);
    }

    static String escapeStr(String s) {
        StringBuilder b = new StringBuilder();
        b.append('"');
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            switch (c) {
                case '"': b.append("\\\""); break;
                case '\\': b.append("\\\\"); break;
                case '\n': b.append("\\n"); break;
                case '\r': b.append("\\r"); break;
                case '\t': b.append("\\t"); break;
                default:
                    if (c < 0x20) b.append(String.format("\\u%04x", (int) c));
                    else b.append(c);
            }
        }
        b.append('"');
        return b.toString();
    }

    static String canonValue(Json v) {
        switch (v.type) {
            case NULL: return "null";
            case BOOL: return v.b ? "true" : "false";
            case NUM: return Long.toString((long) v.num);
            case STR: return escapeStr(v.str);
            case ARR: {
                StringBuilder sb = new StringBuilder("[");
                for (int i = 0; i < v.arr.size(); i++) {
                    if (i > 0) sb.append(',');
                    sb.append(canonValue(v.arr.get(i)));
                }
                sb.append(']');
                return sb.toString();
            }
            case OBJ: {
                List<Integer> idx = new ArrayList<>();
                for (int i = 0; i < v.keys.size(); i++) idx.add(i);
                idx.sort(Comparator.comparing(i -> v.keys.get(i)));
                StringBuilder sb = new StringBuilder("{");
                for (int n = 0; n < idx.size(); n++) {
                    if (n > 0) sb.append(',');
                    int i = idx.get(n);
                    sb.append(escapeStr(v.keys.get(i)));
                    sb.append(':');
                    sb.append(canonValue(v.vals.get(i)));
                }
                sb.append('}');
                return sb.toString();
            }
            default: return "null";
        }
    }

    static class GroupAgg {
        String category;
        int count;
        long sumValue;
        long sumMilli;
        List<String> tags = new ArrayList<>();
    }

    static class BuildResult {
        String encoded;
        int groupCount;
    }

    static BuildResult buildOutput(List<Record> records) {
        records.sort(Comparator.comparing(r -> r.id));
        int docCount = records.size();
        List<Record> active = new ArrayList<>();
        for (Record r : records) {
            if (r.active) active.add(r);
        }
        Map<String, GroupAgg> groups = new HashMap<>();
        for (Record r : active) {
            GroupAgg g = groups.get(r.category);
            if (g == null) {
                g = new GroupAgg();
                g.category = r.category;
                groups.put(r.category, g);
            }
            g.count++;
            g.sumValue += r.value + 1;
            g.sumMilli += scoreMilli(r.score);
            Set<String> tagSet = new TreeSet<>(g.tags);
            tagSet.addAll(r.tags);
            g.tags = new ArrayList<>(tagSet);
        }
        List<String> cats = new ArrayList<>(groups.keySet());
        cats.sort(Comparator.naturalOrder());
        Json root = new Json();
        root.type = JType.OBJ;
        Json jdocs = new Json();
        jdocs.type = JType.NUM;
        jdocs.num = docCount;
        root.keys.add("docs");
        root.vals.add(jdocs);
        Json jgroups = new Json();
        jgroups.type = JType.ARR;
        for (String c : cats) {
            GroupAgg g = groups.get(c);
            Json grp = new Json();
            grp.type = JType.OBJ;
            Json jcat = new Json();
            jcat.type = JType.STR;
            jcat.str = g.category;
            grp.keys.add("category");
            grp.vals.add(jcat);
            Json jcount = new Json();
            jcount.type = JType.NUM;
            jcount.num = g.count;
            grp.keys.add("count");
            grp.vals.add(jcount);
            Json jsm = new Json();
            jsm.type = JType.NUM;
            jsm.num = g.sumMilli;
            grp.keys.add("sum_milli");
            grp.vals.add(jsm);
            Json jsv = new Json();
            jsv.type = JType.NUM;
            jsv.num = g.sumValue;
            grp.keys.add("sum_value");
            grp.vals.add(jsv);
            Json jtags = new Json();
            jtags.type = JType.ARR;
            for (String t : g.tags) {
                Json ts = new Json();
                ts.type = JType.STR;
                ts.str = t;
                jtags.arr.add(ts);
            }
            grp.keys.add("tags");
            grp.vals.add(jtags);
            jgroups.arr.add(grp);
        }
        root.keys.add("groups");
        root.vals.add(jgroups);
        Json jactive = new Json();
        jactive.type = JType.NUM;
        jactive.num = active.size();
        root.keys.add("active");
        root.vals.add(jactive);
        for (Record r : active) {
            reverseRunes(r.id);
        }
        BuildResult br = new BuildResult();
        br.encoded = canonValue(root);
        br.groupCount = cats.size();
        return br;
    }

    static void run(String[] args) throws Exception {
        String mode = parseConfig(args);
        String docPath = "../fixtures/" + docName(mode);
        String streamPath = "../fixtures/" + streamName(mode);
        List<Record> recs;
        try {
            recs = loadDoc(docPath);
        } catch (Exception e) {
            System.err.println("doc: " + e.getMessage());
            System.exit(1);
            return;
        }
        try {
            recs.addAll(loadJsonl(streamPath));
        } catch (Exception e) {
            System.err.println("jsonl: " + e.getMessage());
            System.exit(1);
            return;
        }
        BuildResult built = buildOutput(recs);
        Path outPath = Path.of(System.getProperty("java.io.tmpdir"), "complex-json-out.json");
        Files.writeString(outPath, built.encoded, StandardCharsets.UTF_8);
        String round = Files.readString(outPath, StandardCharsets.UTF_8);
        int rt = round.equals(built.encoded) ? 1 : 0;
        long h = fnv1a64Bytes(built.encoded.getBytes(StandardCharsets.UTF_8));
        System.out.printf(
                "RESULT version=%d program=%s mode=%s docs=%d groups=%d roundtrip=%d checksum=%016x%n",
                VERSION, PROGRAM, mode, recs.size(), built.groupCount, rt, h);
    }

    public static void main(String[] args) throws Exception {
        run(args);
    }
}
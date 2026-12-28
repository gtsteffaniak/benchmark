import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;

public class Main {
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

    enum JType { NULL, BOOL, NUM, INT, STR, ARR, OBJ }

    static class Json {
        JType type = JType.NULL;
        boolean b;
        double num;
        long i;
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

    static String reverseString(String s) {
        return new StringBuilder(s).reverse().toString();
    }

    static Json transform(Json v) {
        Json out = new Json();
        if (v.type == JType.OBJ) {
            out.type = JType.OBJ;
            List<Integer> idx = new ArrayList<>();
            for (int i = 0; i < v.keys.size(); i++) idx.add(i);
            idx.sort(Comparator.comparing(i -> v.keys.get(i)));
            for (int i : idx) {
                out.keys.add(v.keys.get(i));
                out.vals.add(transform(v.vals.get(i)));
            }
            return out;
        }
        if (v.type == JType.ARR) {
            out.type = JType.ARR;
            for (Json x : v.arr) out.arr.add(transform(x));
            return out;
        }
        if (v.type == JType.NUM) {
            double t = v.num;
            if (t == (double) (long) t) {
                out.type = JType.INT;
                out.i = (long) t + 1;
                return out;
            }
            return v;
        }
        if (v.type == JType.INT) {
            out.type = JType.INT;
            out.i = v.i + 1;
            return out;
        }
        if (v.type == JType.STR) {
            out.type = JType.STR;
            out.str = reverseString(v.str);
            return out;
        }
        return v;
    }

    static int countObjects(Json v) {
        if (v.type == JType.OBJ) {
            int n = 1;
            for (Json x : v.vals) n += countObjects(x);
            return n;
        }
        if (v.type == JType.ARR) {
            int n = 0;
            for (Json x : v.arr) n += countObjects(x);
            return n;
        }
        return 0;
    }

    static void writeEscaped(StringBuilder out, String s) {
        out.append('"');
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            switch (c) {
                case '"': out.append("\\\""); break;
                case '\\': out.append("\\\\"); break;
                case '<': out.append("\\u003c"); break;
                case '>': out.append("\\u003e"); break;
                case '&': out.append("\\u0026"); break;
                case '\b': out.append("\\b"); break;
                case '\f': out.append("\\f"); break;
                case '\n': out.append("\\n"); break;
                case '\r': out.append("\\r"); break;
                case '\t': out.append("\\t"); break;
                default:
                    if (c < 0x20) out.append(String.format("\\u%04x", (int) c));
                    else out.append(c);
            }
        }
        out.append('"');
    }

    static void serialize(Json v, StringBuilder out) {
        switch (v.type) {
            case NULL: out.append("null"); break;
            case BOOL: out.append(v.b ? "true" : "false"); break;
            case INT: out.append(Long.toString(v.i)); break;
            case NUM:
                if (Double.isFinite(v.num) && v.num == (double) (long) v.num) {
                    out.append(Long.toString((long) v.num));
                } else {
                    out.append(Double.toString(v.num));
                }
                break;
            case STR: writeEscaped(out, v.str); break;
            case ARR:
                out.append('[');
                for (int i = 0; i < v.arr.size(); i++) {
                    if (i > 0) out.append(',');
                    serialize(v.arr.get(i), out);
                }
                out.append(']');
                break;
            case OBJ:
                List<Integer> idx = new ArrayList<>();
                for (int i = 0; i < v.keys.size(); i++) idx.add(i);
                idx.sort(Comparator.comparing(i -> v.keys.get(i)));
                out.append('{');
                for (int n = 0; n < idx.size(); n++) {
                    if (n > 0) out.append(',');
                    int i = idx.get(n);
                    writeEscaped(out, v.keys.get(i));
                    out.append(':');
                    serialize(v.vals.get(i), out);
                }
                out.append('}');
                break;
        }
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
        if (fixture.isEmpty()) fixture = mode.equals("verify") ? "../fixtures/doc-tiny.json" : "../fixtures/doc-full.json";
        String wl = System.getenv("BENCH_WORKLOAD");
        if (wl != null && !wl.isEmpty()) {
            new Parser(wl).parseValue();
        }

        String raw;
        try {
            raw = Files.readString(Path.of(fixture), StandardCharsets.UTF_8);
        } catch (Exception e) {
            System.err.println("read: " + e.getMessage());
            System.exit(1);
            return;
        }
        Parser p = new Parser(raw);
        Json data = p.parseValue();
        if (data == null) {
            System.err.println("json: parse error");
            System.exit(1);
            return;
        }
        Json out = transform(data);
        StringBuilder encoded = new StringBuilder();
        serialize(out, encoded);
        Parser p2 = new Parser(encoded.toString());
        Json norm = p2.parseValue();
        encoded.setLength(0);
        serialize(norm, encoded);
        int objs = countObjects(out);
        long h = fnv1a64Bytes(encoded.toString().getBytes(StandardCharsets.UTF_8));
        System.out.printf("RESULT version=1 program=08-json-parse-gen mode=%s objects=%d checksum=%016x%n",
                mode, objs, h);
    }
}

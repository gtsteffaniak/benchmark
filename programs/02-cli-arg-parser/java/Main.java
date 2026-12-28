import java.io.BufferedReader;
import java.io.FileInputStream;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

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

    static class Parser {
        final String s;
        int i;
        Parser(String s) { this.s = s; this.i = 0; }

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

        boolean skipValue() {
            skipWs();
            if (i >= s.length()) return false;
            char c0 = s.charAt(i);
            if (c0 == '"') return parseString() != null;
            if (c0 == '{' || c0 == '[') {
                char open = c0;
                char close = open == '{' ? '}' : ']';
                i++;
                int depth = 1;
                while (i < s.length() && depth > 0) {
                    char c = s.charAt(i);
                    if (c == '"') {
                        if (parseString() == null) return false;
                        continue;
                    }
                    if (c == open) depth++;
                    else if (c == close) depth--;
                    i++;
                }
                return depth == 0;
            }
            while (i < s.length()) {
                char c = s.charAt(i);
                if (c == ',' || c == '}' || c == ']' || c == ' ' || c == '\t' || c == '\n' || c == '\r') break;
                i++;
            }
            return true;
        }

        List<String> parseArgvLine() {
            skipWs();
            if (i >= s.length() || s.charAt(i) != '{') return null;
            i++;
            List<String> argv = null;
            while (true) {
                skipWs();
                if (i < s.length() && s.charAt(i) == '}') { i++; return argv; }
                String key = parseString();
                if (key == null) return null;
                skipWs();
                if (i >= s.length() || s.charAt(i) != ':') return null;
                i++;
                skipWs();
                if (key.equals("argv")) {
                    if (i >= s.length() || s.charAt(i) != '[') return null;
                    i++;
                    argv = new ArrayList<>();
                    while (true) {
                        skipWs();
                        if (i < s.length() && s.charAt(i) == ']') { i++; break; }
                        String item = parseString();
                        if (item == null) return null;
                        argv.add(item);
                        skipWs();
                        if (i < s.length() && s.charAt(i) == ',') { i++; continue; }
                        if (i < s.length() && s.charAt(i) == ']') { i++; break; }
                        return null;
                    }
                } else if (!skipValue()) {
                    return null;
                }
                skipWs();
                if (i < s.length() && s.charAt(i) == ',') { i++; continue; }
                if (i < s.length() && s.charAt(i) == '}') { i++; return argv; }
                return null;
            }
        }
    }

    static Integer workloadVectors() {
        String raw = System.getenv("BENCH_WORKLOAD");
        if (raw == null || raw.isEmpty()) return null;
        Parser p = new Parser(raw);
        p.skipWs();
        if (p.i >= p.s.length() || p.s.charAt(p.i) != '{') return null;
        p.i++;
        while (true) {
            p.skipWs();
            if (p.i < p.s.length() && p.s.charAt(p.i) == '}') return null;
            String key = p.parseString();
            if (key == null) return null;
            p.skipWs();
            if (p.i >= p.s.length() || p.s.charAt(p.i) != ':') return null;
            p.i++;
            p.skipWs();
            if (key.equals("vectors")) {
                int start = p.i;
                if (p.i < p.s.length() && (p.s.charAt(p.i) == '-' || p.s.charAt(p.i) == '+')) p.i++;
                while (p.i < p.s.length() && Character.isDigit(p.s.charAt(p.i))) p.i++;
                if (p.i < p.s.length() && p.s.charAt(p.i) == '.') {
                    p.i++;
                    while (p.i < p.s.length() && Character.isDigit(p.s.charAt(p.i))) p.i++;
                }
                if (p.i == start) return null;
                try {
                    return (int) Double.parseDouble(p.s.substring(start, p.i));
                } catch (NumberFormatException e) {
                    return null;
                }
            }
            if (!p.skipValue()) return null;
            p.skipWs();
            if (p.i < p.s.length() && p.s.charAt(p.i) == ',') { p.i++; continue; }
            return null;
        }
    }

    static int[] parseArgv(List<String> args) {
        int flags = 0, pos = 0, i = 0;
        while (i < args.size()) {
            String a = args.get(i);
            if (a.equals("--verbose")) {
                flags++;
                i++;
            } else if (a.equals("-n")) {
                flags += 2;
                i += 2;
            } else if (a.length() > 7 && a.startsWith("--mode=")) {
                i++;
            } else if (!a.isEmpty() && a.charAt(0) == '-') {
                flags += 4;
                i++;
            } else {
                pos++;
                i++;
            }
        }
        return new int[] {flags, pos};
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
        int limit = mode.equals("bench") ? 50000 : 200;
        if (fixture.isEmpty()) {
            fixture = mode.equals("verify") ? "../fixtures/argv-tiny.txt" : "../fixtures/argv-full.txt";
        }
        Integer ov = workloadVectors();
        if (ov != null) limit = ov;

        long h = FNV_OFFSET;
        int totalFlags = 0, totalPos = 0;
        try (BufferedReader br = new BufferedReader(new InputStreamReader(new FileInputStream(fixture), StandardCharsets.UTF_8))) {
            String line;
            int i = 0;
            while (i < limit && (line = br.readLine()) != null) {
                i++;
                Parser p = new Parser(line);
                List<String> argv = p.parseArgvLine();
                if (argv != null) {
                    int[] fp = parseArgv(argv);
                    totalFlags += fp[0];
                    totalPos += fp[1];
                    h = fnv1a64U64(h, fp[0] & 0xffffffffL);
                    h = fnv1a64U64(h, fp[1] & 0xffffffffL);
                }
            }
        } catch (Exception e) {
            System.err.println("open fixture: " + e.getMessage());
            System.exit(1);
        }
        System.out.printf("RESULT version=1 program=02-cli-arg-parser mode=%s vectors=%d flags=%d positionals=%d checksum=%016x%n",
                mode, limit, totalFlags, totalPos, h);
    }
}

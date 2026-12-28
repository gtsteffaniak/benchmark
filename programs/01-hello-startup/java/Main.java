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

    static int skipWs(String s, int i) {
        while (i < s.length()) {
            char c = s.charAt(i);
            if (c != ' ' && c != '\t' && c != '\n' && c != '\r') break;
            i++;
        }
        return i;
    }

    static class ParseStr {
        String value;
        int next;
        ParseStr(String value, int next) {
            this.value = value;
            this.next = next;
        }
    }

    static ParseStr parseJsonString(String s, int i) {
        if (i >= s.length() || s.charAt(i) != '"') return null;
        i++;
        StringBuilder out = new StringBuilder();
        while (i < s.length()) {
            char c = s.charAt(i);
            if (c == '"') return new ParseStr(out.toString(), i + 1);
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
                    default:
                        return null;
                }
                i++;
                continue;
            }
            out.append(c);
            i++;
        }
        return null;
    }

    static String workloadGreeting() {
        String raw = System.getenv("BENCH_WORKLOAD");
        if (raw == null || raw.isEmpty()) return null;
        int i = skipWs(raw, 0);
        if (i >= raw.length() || raw.charAt(i) != '{') return null;
        i++;
        while (true) {
            i = skipWs(raw, i);
            if (i < raw.length() && raw.charAt(i) == '}') return null;
            ParseStr key = parseJsonString(raw, i);
            if (key == null) return null;
            i = skipWs(raw, key.next);
            if (i >= raw.length() || raw.charAt(i) != ':') return null;
            i = skipWs(raw, i + 1);
            if (key.value.equals("greeting")) {
                if (i < raw.length() && raw.charAt(i) == '"') {
                    ParseStr val = parseJsonString(raw, i);
                    return val == null ? null : val.value;
                }
                return null;
            }
            if (i < raw.length() && raw.charAt(i) == '"') {
                ParseStr tmp = parseJsonString(raw, i);
                if (tmp == null) return null;
                i = tmp.next;
            } else {
                while (i < raw.length() && raw.charAt(i) != ',' && raw.charAt(i) != '}') i++;
            }
            i = skipWs(raw, i);
            if (i < raw.length() && raw.charAt(i) == ',') {
                i++;
                continue;
            }
            return null;
        }
    }

    public static void main(String[] args) {
        String mode = "verify";
        for (String a : args) {
            if (a.startsWith("--mode=")) mode = a.substring(7);
        }
        if (!mode.equals("verify") && !mode.equals("bench")) mode = "verify";
        String greeting = "benchmark-hello-v1";
        String ov = workloadGreeting();
        if (ov != null) greeting = ov;
        System.out.println(greeting);
        long csum = fnv1a64Bytes(greeting.getBytes(java.nio.charset.StandardCharsets.UTF_8));
        System.out.printf("RESULT version=1 program=01-hello-startup mode=%s lines=1 checksum=%016x%n", mode, csum);
    }
}

package finale.kernelsrc;

import java.util.Map;

/** 08-json-parse-gen */
public final class K08 {
    private K08() {}

    /** Emits the transformed document: integers incremented, strings reversed, keys sorted. */
    private static void write(Json v, StringBuilder out) {
        switch (v.type) {
            case NULL -> out.append("null");
            case BOOL -> out.append(v.b);
            case NUM -> {
                if (v.num == (double) (long) v.num) out.append((long) v.num + 1);
                else out.append(v.num);
            }
            case STR -> escape(new StringBuilder(v.str).reverse().toString(), out);
            case ARR -> {
                out.append('[');
                for (int i = 0; i < v.arr.size(); i++) {
                    if (i > 0) out.append(',');
                    write(v.arr.get(i), out);
                }
                out.append(']');
            }
            case OBJ -> {
                out.append('{');
                String sep = "";
                for (Map.Entry<String, Json> e : v.obj.entrySet()) {
                    out.append(sep);
                    sep = ",";
                    escape(e.getKey(), out);
                    out.append(':');
                    write(e.getValue(), out);
                }
                out.append('}');
            }
        }
    }

    private static void escape(String s, StringBuilder out) {
        out.append('"');
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            switch (c) {
                case '"' -> out.append("\\\"");
                case '\\' -> out.append("\\\\");
                case '\b' -> out.append("\\b");
                case '\f' -> out.append("\\f");
                case '\n' -> out.append("\\n");
                case '\r' -> out.append("\\r");
                case '\t' -> out.append("\\t");
                default -> {
                    if (c < 0x20 || c > 0x7e) out.append(String.format("\\u%04x", (int) c));
                    else out.append(c);
                }
            }
        }
        out.append('"');
    }

    public static long checksum() {
        Json data = Json.parse(Support.read(Support.fixture("../../08-json-parse-gen/fixtures/doc-tiny.json")));
        if (data == null) throw new IllegalStateException("json: parse error");
        StringBuilder out = new StringBuilder();
        write(data, out);
        return Support.fnv(out.toString());
    }
}

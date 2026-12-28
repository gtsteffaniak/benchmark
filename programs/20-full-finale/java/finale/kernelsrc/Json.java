package finale.kernelsrc;

import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;

final class Json {
    enum Type { NULL, BOOL, NUM, STR, ARR, OBJ }

    final Type type;
    boolean b;
    double num;
    String str;
    List<Json> arr;
    Map<String, Json> obj;

    Json(Type type) {
        this.type = type;
    }

    /** Returns null on malformed input. */
    static Json parse(String s) {
        return new Parser(s).value();
    }

    private static final class Parser {
        private final String s;
        private int i;

        Parser(String s) {
            this.s = s;
        }

        private void skipWs() {
            while (i < s.length()) {
                char c = s.charAt(i);
                if (c != ' ' && c != '\t' && c != '\n' && c != '\r') break;
                i++;
            }
        }

        private boolean eat(char c) {
            skipWs();
            if (i >= s.length() || s.charAt(i) != c) return false;
            i++;
            return true;
        }

        Json value() {
            skipWs();
            if (i >= s.length()) return null;
            char c = s.charAt(i);
            if (c == '{') return object();
            if (c == '[') return array();
            if (c == '"') {
                String str = string();
                if (str == null) return null;
                Json j = new Json(Type.STR);
                j.str = str;
                return j;
            }
            if (s.startsWith("null", i)) {
                i += 4;
                return new Json(Type.NULL);
            }
            if (s.startsWith("true", i)) {
                i += 4;
                Json j = new Json(Type.BOOL);
                j.b = true;
                return j;
            }
            if (s.startsWith("false", i)) {
                i += 5;
                return new Json(Type.BOOL);
            }
            return number();
        }

        private Json object() {
            i++;
            Json j = new Json(Type.OBJ);
            j.obj = new TreeMap<>();
            if (eat('}')) return j;
            while (true) {
                skipWs();
                String key = string();
                if (key == null || !eat(':')) return null;
                Json v = value();
                if (v == null) return null;
                j.obj.put(key, v);
                if (eat(',')) continue;
                return eat('}') ? j : null;
            }
        }

        private Json array() {
            i++;
            Json j = new Json(Type.ARR);
            j.arr = new ArrayList<>();
            if (eat(']')) return j;
            while (true) {
                Json v = value();
                if (v == null) return null;
                j.arr.add(v);
                if (eat(',')) continue;
                return eat(']') ? j : null;
            }
        }

        private String string() {
            if (i >= s.length() || s.charAt(i) != '"') return null;
            i++;
            StringBuilder out = new StringBuilder();
            while (i < s.length()) {
                char c = s.charAt(i++);
                if (c == '"') return out.toString();
                if (c != '\\') {
                    out.append(c);
                    continue;
                }
                if (i >= s.length()) return null;
                char e = s.charAt(i++);
                switch (e) {
                    case '"', '\\', '/' -> out.append(e);
                    case 'b' -> out.append('\b');
                    case 'f' -> out.append('\f');
                    case 'n' -> out.append('\n');
                    case 'r' -> out.append('\r');
                    case 't' -> out.append('\t');
                    case 'u' -> {
                        if (i + 4 > s.length()) return null;
                        try {
                            out.append((char) Integer.parseInt(s.substring(i, i + 4), 16));
                        } catch (NumberFormatException ex) {
                            return null;
                        }
                        i += 4;
                    }
                    default -> {
                        return null;
                    }
                }
            }
            return null;
        }

        private Json number() {
            int start = i;
            while (i < s.length() && "+-.eE0123456789".indexOf(s.charAt(i)) >= 0) i++;
            try {
                Json j = new Json(Type.NUM);
                j.num = Double.parseDouble(s.substring(start, i));
                return j;
            } catch (NumberFormatException e) {
                return null;
            }
        }
    }
}

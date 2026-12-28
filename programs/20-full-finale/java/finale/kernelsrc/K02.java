package finale.kernelsrc;

import finale.Fnv;
import java.util.List;

/** 02-cli-arg-parser */
public final class K02 {
    private K02() {}

    public static long checksum() {
        int limit = Support.workload("vectors", 200);
        List<String> lines = Support.lines(Support.fixture("../../02-cli-arg-parser/fixtures/argv-tiny.txt"));
        long h = Fnv.OFFSET;
        for (int n = 0; n < lines.size() && n < limit; n++) {
            Json line = Json.parse(lines.get(n));
            List<Json> argv = line.obj.get("argv").arr;
            long flags = 0, pos = 0;
            for (int i = 0; i < argv.size(); ) {
                String a = argv.get(i).str;
                if (a.equals("--verbose")) {
                    flags++;
                    i++;
                } else if (a.equals("-n")) {
                    flags += 2;
                    i += 2;
                } else if (a.startsWith("--mode=")) {
                    i++;
                } else if (a.startsWith("-")) {
                    flags += 4;
                    i++;
                } else {
                    pos++;
                    i++;
                }
            }
            h = Fnv.u64(h, flags);
            h = Fnv.u64(h, pos);
        }
        return h;
    }
}

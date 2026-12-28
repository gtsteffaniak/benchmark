package finale.kernelsrc;

import finale.Fnv;
import java.util.Iterator;
import java.util.LinkedHashMap;
import java.util.List;

/** 11-lru-cache-sim */
public final class K11 {
    private K11() {}

    public static long checksum() {
        int capacity = Support.workload("capacity", 256);
        int limit = Support.workload("ops", 50_000);
        List<String> lines = Support.lines(Support.fixture("../../11-lru-cache-sim/fixtures/ops-tiny.txt"));
        LinkedHashMap<String, String> cache = new LinkedHashMap<>(16, 0.75f, true);
        long hits = 0, evictions = 0;
        long h = Fnv.OFFSET;
        for (int i = 0; i < lines.size() && i < limit; i++) {
            String[] f = Support.fields(lines.get(i));
            if (f.length >= 3 && f[0].equals("PUT")) {
                cache.put(f[1], f[2]);
                if (cache.size() > capacity) {
                    Iterator<String> eldest = cache.keySet().iterator();
                    String evicted = eldest.next();
                    eldest.remove();
                    evictions++;
                    h = Support.fnv(evicted);
                }
            } else if (f.length >= 2 && f[0].equals("GET")) {
                String v = cache.get(f[1]);
                if (v != null) {
                    hits++;
                    h = Support.fnv(v);
                }
            }
        }
        h = Support.fnv(String.join(",", cache.keySet()));
        h = Fnv.u64(h, hits);
        return Fnv.u64(h, evictions);
    }
}

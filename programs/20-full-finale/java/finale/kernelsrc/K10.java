package finale.kernelsrc;

import finale.Fnv;
import java.util.ArrayList;
import java.util.Collections;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/** 10-log-scan */
public final class K10 {
    private K10() {}

    public static long checksum() {
        int limit = Support.workload("lines", 5000);
        int topk = Support.workload("topk", 10);
        List<String> lines = Support.lines(Support.fixture("../../10-log-scan/fixtures/access-tiny.log"));
        List<Integer> lats = new ArrayList<>();
        Map<String, Integer> counts = new HashMap<>();
        int status200 = 0;
        for (int i = 0; i < lines.size() && i < limit; i++) {
            String[] parts = Support.fields(lines.get(i));
            if (parts.length < 6) continue;
            lats.add(Integer.parseInt(parts[5]));
            if (Integer.parseInt(parts[3]) == 200) status200++;
            counts.merge(parts[2], 1, Integer::sum);
        }
        List<Map.Entry<String, Integer>> top = new ArrayList<>(counts.entrySet());
        top.sort((a, b) -> {
            int c = b.getValue().compareTo(a.getValue());
            return c != 0 ? c : a.getKey().compareTo(b.getKey());
        });

        Collections.sort(lats);
        int p95 = lats.isEmpty() ? 0 : lats.get(Math.max(1, (95 * lats.size() + 99) / 100) - 1);
        long h = Fnv.OFFSET;
        h = Fnv.u64(h, lats.size());
        h = Fnv.u64(h, status200);
        h = Fnv.u64(h, p95);
        for (Map.Entry<String, Integer> e : top.subList(0, Math.min(topk, top.size()))) {
            h = Fnv.u64(Support.fnv(e.getKey()), e.getValue());
        }
        return h;
    }
}

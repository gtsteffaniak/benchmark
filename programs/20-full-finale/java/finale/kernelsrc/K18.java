package finale.kernelsrc;

import finale.Fnv;
import java.util.ArrayList;
import java.util.Collections;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/** 18-mini-kv-engine */
public final class K18 {
    private K18() {}

    public static long checksum() {
        int limit = Support.workload("ops", 10_000);
        List<String> lines = Support.lines(Support.fixture("../../18-mini-kv-engine/fixtures/wal-tiny.txt"));
        Map<String, String> store = new HashMap<>();
        for (int i = 0; i < lines.size() && i < limit; i++) {
            String[] parts = Support.fields(lines.get(i));
            if (parts.length < 2) continue;
            switch (parts[0]) {
                case "PUT" -> {
                    if (parts.length >= 3) store.put(parts[1], parts[2]);
                }
                // The GET hash is part of the workload; the final key-order hash replaces its value.
                case "GET" -> Support.fnv(store.getOrDefault(parts[1], ""));
                case "DEL" -> store.remove(parts[1]);
                default -> {
                }
            }
        }
        List<String> keys = new ArrayList<>(store.keySet());
        Collections.sort(keys);
        if (keys.size() > 1024) {
            List<String> evicted = keys.subList(0, keys.size() - 512);
            evicted.forEach(store::remove);
            evicted.clear();
        }
        return Fnv.u64(Support.fnv(String.join(",", keys)), store.size());
    }
}

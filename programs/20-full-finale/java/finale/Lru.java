package finale;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

public final class Lru {
    private final int cap;
    private final List<String> order = new ArrayList<>();
    private final Map<String, Integer> data = new HashMap<>();

    public Lru(int cap) {
        this.cap = cap;
    }

    public void put(String k, int v) {
        if (!data.containsKey(k)) order.add(k);
        data.put(k, v);
        while (order.size() > cap) {
            String del = order.remove(0);
            data.remove(del);
        }
    }

    public long sum() {
        long s = 0;
        for (int v : data.values()) s += v;
        return s;
    }
}

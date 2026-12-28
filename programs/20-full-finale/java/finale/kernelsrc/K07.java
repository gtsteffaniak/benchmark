package finale.kernelsrc;

import finale.Fnv;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.PriorityQueue;

/** 07-graph-dijkstra */
public final class K07 {
    private static final long INF = 1_000_000_000_000_000_000L;

    private K07() {}

    private static final class Lcg {
        private long state;

        Lcg(long seed) {
            state = seed;
        }

        int next(long bound) {
            state = state * 6364136223846793005L + 1442695040888963407L;
            return (int) Long.remainderUnsigned(state, bound);
        }
    }

    public static long checksum() {
        int nodes = Support.workload("nodes", 2000);
        List<List<int[]>> adj = new ArrayList<>(nodes);
        Lcg rnd = new Lcg(nodes);
        for (int u = 0; u < nodes; u++) {
            int k = 3 + rnd.next(4);
            List<int[]> edges = new ArrayList<>(k);
            for (int i = 0; i < k; i++) {
                int v = (u + 1 + rnd.next(nodes - 1L)) % nodes;
                int w = 1 + rnd.next(1000);
                edges.add(new int[] {v, w});
            }
            adj.add(edges);
        }

        long[] dist = new long[nodes];
        Arrays.fill(dist, INF);
        dist[0] = 0;
        PriorityQueue<long[]> pq = new PriorityQueue<>((a, b) -> {
            int c = Long.compare(a[0], b[0]);
            return c != 0 ? c : Long.compare(a[1], b[1]);
        });
        pq.add(new long[] {0, 0});
        while (!pq.isEmpty()) {
            long[] item = pq.poll();
            long d = item[0];
            int u = (int) item[1];
            if (d != dist[u]) continue;
            for (int[] e : adj.get(u)) {
                long nd = d + e[1];
                if (nd < dist[e[0]]) {
                    dist[e[0]] = nd;
                    pq.add(new long[] {nd, e[0]});
                }
            }
        }

        long h = Fnv.OFFSET;
        for (int i = 0; i < nodes; i++) {
            if (dist[i] < INF) h = Fnv.u64(h, ((long) i << 32) ^ dist[i]);
        }
        return h;
    }
}

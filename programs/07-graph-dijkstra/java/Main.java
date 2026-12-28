import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.PriorityQueue;

public class Main {
    static final long FNV_OFFSET = 0xcbf29ce484222325L;
    static final long FNV_PRIME = 0x100000001b3L;
    static final long INF = 1000000000000000000L;

    static long fnv1a64U64(long h, long x) {
        h ^= x;
        for (int shift = 0; shift < 64; shift += 8) {
            long b = (x >>> shift) & 0xffL;
            h ^= b;
            h *= FNV_PRIME;
        }
        return h;
    }

    static Long workloadLong(String key) {
        String raw = System.getenv("BENCH_WORKLOAD");
        if (raw == null || raw.isEmpty()) return null;
        String pat = "\"" + key + "\"";
        int idx = raw.indexOf(pat);
        if (idx < 0) return null;
        int i = idx + pat.length();
        while (i < raw.length() && (raw.charAt(i) == ' ' || raw.charAt(i) == '\t')) i++;
        if (i >= raw.length() || raw.charAt(i) != ':') return null;
        i++;
        while (i < raw.length() && (raw.charAt(i) == ' ' || raw.charAt(i) == '\t')) i++;
        int start = i;
        if (i < raw.length() && (raw.charAt(i) == '-' || raw.charAt(i) == '+')) i++;
        while (i < raw.length()) {
            char c = raw.charAt(i);
            if ((c >= '0' && c <= '9') || c == '.') i++;
            else break;
        }
        if (i == start) return null;
        try {
            return (long) Double.parseDouble(raw.substring(start, i));
        } catch (NumberFormatException e) {
            return null;
        }
    }

    static long lcg(long[] state) {
        state[0] = state[0] * 6364136223846793005L + 1442695040888963407L;
        return state[0];
    }

    static long umod(long x, long m) {
        return Long.remainderUnsigned(x, m);
    }

    public static void main(String[] args) {
        String mode = "verify";
        for (String a : args) {
            if (a.startsWith("--mode=")) mode = a.substring(7);
        }
        if (!mode.equals("verify") && !mode.equals("bench")) mode = "verify";
        int nodes = mode.equals("bench") ? 100000 : 2000;
        Long ov = workloadLong("nodes");
        if (ov != null) nodes = ov.intValue();

        @SuppressWarnings("unchecked")
        List<int[]>[] adj = new List[nodes];
        for (int i = 0; i < nodes; i++) adj[i] = new ArrayList<>();
        long[] state = new long[] { nodes };
        int edges = 0;
        for (int u = 0; u < nodes; u++) {
            int k = 3 + (int) umod(lcg(state), 4);
            for (int i = 0; i < k; i++) {
                int v = (u + 1 + (int) umod(lcg(state), nodes - 1L)) % nodes;
                int w = 1 + (int) umod(lcg(state), 1000);
                adj[u].add(new int[] {v, w});
                edges++;
            }
        }

        long[] dist = new long[nodes];
        Arrays.fill(dist, INF);
        dist[0] = 0;
        PriorityQueue<long[]> pq = new PriorityQueue<>((a, b) -> {
            int c = Long.compare(a[0], b[0]);
            if (c != 0) return c;
            return Long.compare(a[1], b[1]);
        });
        pq.add(new long[] {0, 0});
        while (!pq.isEmpty()) {
            long[] it = pq.poll();
            long d = it[0];
            int u = (int) it[1];
            if (d != dist[u]) continue;
            for (int[] e : adj[u]) {
                int v = e[0];
                int w = e[1];
                long nd = d + w;
                if (nd < dist[v]) {
                    dist[v] = nd;
                    pq.add(new long[] {nd, v});
                }
            }
        }

        int reach = 0;
        long h = FNV_OFFSET;
        for (int i = 0; i < nodes; i++) {
            if (dist[i] < INF) {
                reach++;
                long packed = ((long) i << 32) | (dist[i] & 0xffffffffL);
                h = fnv1a64U64(h, packed);
            }
        }
        System.out.printf("RESULT version=1 program=07-graph-dijkstra mode=%s nodes=%d edges=%d reachable=%d checksum=%016x%n",
                mode, nodes, edges, reach, h);
    }
}

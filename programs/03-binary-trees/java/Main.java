public class Main {
    static final long FNV_OFFSET = 0xcbf29ce484222325L;
    static final long FNV_PRIME = 0x100000001b3L;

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

    static class Node {
        int val;
        Node left, right;
        Node(int val, Node left, Node right) {
            this.val = val;
            this.left = left;
            this.right = right;
        }
    }

    static Node makeTree(int depth, int val) {
        if (depth <= 0) return null;
        return new Node(val, makeTree(depth - 1, val * 2 + 1), makeTree(depth - 1, val * 2 + 2));
    }

    static long[] walk(Node n, long h) {
        if (n == null) return new long[] {h, 0};
        h = fnv1a64U64(h, n.val & 0xffffffffL);
        long[] l = walk(n.left, h);
        long[] r = walk(n.right, l[0]);
        return new long[] {r[0], 1 + l[1] + r[1]};
    }

    public static void main(String[] args) {
        String mode = "verify";
        for (String a : args) {
            if (a.startsWith("--mode=")) mode = a.substring(7);
        }
        if (!mode.equals("verify") && !mode.equals("bench")) mode = "verify";
        int depth = mode.equals("bench") ? 18 : 12;
        Long ov = workloadLong("depth");
        if (ov != null) depth = ov.intValue();
        Node root = makeTree(depth, 0);
        long[] res = walk(root, FNV_OFFSET);
        System.out.printf("RESULT version=1 program=03-binary-trees mode=%s depth=%d nodes=%d checksum=%016x%n",
                mode, depth, res[1], res[0]);
    }
}

package finale.kernelsrc;

import finale.Fnv;

/** 03-binary-trees */
public final class K03 {
    private record Node(int val, Node left, Node right) {}

    private K03() {}

    private static Node makeTree(int depth, int val) {
        if (depth <= 0) return null;
        return new Node(val, makeTree(depth - 1, val * 2 + 1), makeTree(depth - 1, val * 2 + 2));
    }

    private static long walk(Node n, long h) {
        if (n == null) return h;
        h = Fnv.u64(h, n.val() & 0xffffffffL);
        return walk(n.right(), walk(n.left(), h));
    }

    public static long checksum() {
        return walk(makeTree(Support.workload("depth", 12), 0), Fnv.OFFSET);
    }
}

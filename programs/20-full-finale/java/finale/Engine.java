package finale;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.zip.CRC32;

public final class Engine {
    private byte[] wal = new byte[0];
    private final Map<Integer, Long> keys = new HashMap<>();
    private long stats;

    public synchronized void replay(byte[] seed) {
        wal = compressLz(seed);
        CRC32 crc = new CRC32();
        crc.update(wal);
        stats = crc.getValue();
    }

    public synchronized void record(int job, long hash) {
        keys.put(job, hash);
        stats = Fnv.u64(stats, hash);
    }

    public synchronized long stats() {
        return stats;
    }

    private static byte[] compressLz(byte[] in) {
        if (in.length < 4) return in.clone();
        List<Byte> out = new ArrayList<>();
        int n = in.length;
        out.add((byte) ((n >> 24) & 0xff));
        out.add((byte) ((n >> 16) & 0xff));
        out.add((byte) ((n >> 8) & 0xff));
        out.add((byte) (n & 0xff));
        for (int i = 0; i < n; ) {
            int bestOff = 0, bestLen = 0;
            for (int off = 1; off <= 255 && i - off >= 0; off++) {
                int ln = 0;
                while (i + ln < n && in[i - off + ln] == in[i + ln] && ln < 255) ln++;
                if (ln > bestLen) {
                    bestLen = ln;
                    bestOff = off;
                }
            }
            if (bestLen >= 3) {
                out.add((byte) 0);
                out.add((byte) bestOff);
                out.add((byte) bestLen);
                i += bestLen;
            } else {
                out.add(in[i]);
                i++;
            }
        }
        byte[] arr = new byte[out.size()];
        for (int i = 0; i < out.size(); i++) arr[i] = out.get(i);
        return arr;
    }
}

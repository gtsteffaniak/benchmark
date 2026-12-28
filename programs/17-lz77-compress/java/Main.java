import java.io.FileInputStream;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import java.util.zip.CRC32;

public class Main {
    static final long FNV_OFFSET = 0xcbf29ce484222325L;
    static final long FNV_PRIME = 0x100000001b3L;
    static final int WINDOW = 4096;
    static final int LOOK = 16;

    static long fnv1a64U64(long h, long x) {
        h ^= x;
        for (int shift = 0; shift < 64; shift += 8) {
            h ^= (x >>> shift) & 0xffL;
            h *= FNV_PRIME;
        }
        return h;
    }

    static List<Byte> compress(byte[] data) {
        List<Byte> out = new ArrayList<>();
        int i = 0;
        while (i < data.length) {
            int bestLen = 0, bestDist = 0;
            int start = Math.max(0, i - WINDOW);
            for (int j = start; j < i; j++) {
                int length = 0;
                while (length < LOOK && i + length < data.length && data[j + length] == data[i + length]) length++;
                if (length > bestLen) {
                    bestLen = length;
                    bestDist = i - j;
                }
            }
            if (bestLen >= 3) {
                out.add((byte) ((bestDist >> 8) & 0xff));
                out.add((byte) (bestDist & 0xff));
                out.add((byte) bestLen);
                i += bestLen;
            } else {
                out.add((byte) 0);
                out.add(data[i++]);
            }
        }
        return out;
    }

    static byte[] decompress(List<Byte> comp, int origLen) {
        byte[] out = new byte[origLen];
        int oi = 0;
        int i = 0;
        while (i < comp.size() && oi < origLen) {
            if (comp.get(i) == 0) {
                out[oi++] = comp.get(i + 1);
                i += 2;
            } else {
                int dist = ((comp.get(i) & 0xff) << 8) | (comp.get(i + 1) & 0xff);
                int ln = comp.get(i + 2) & 0xff;
                i += 3;
                int pos = oi - dist;
                for (int k = 0; k < ln; k++) out[oi++] = out[pos++];
            }
        }
        return out;
    }

    public static void main(String[] args) throws Exception {
        String mode = "verify";
        String fixture = System.getenv("BENCH_FIXTURE");
        if (fixture == null) fixture = "";
        for (String a : args) {
            if (a.startsWith("--mode=")) mode = a.substring(7);
            else if (!a.isEmpty() && a.charAt(0) != '-' && fixture.isEmpty()) fixture = a;
        }
        if (!mode.equals("verify") && !mode.equals("bench")) mode = "verify";
        int maxb = mode.equals("bench") ? 20971520 : 524288;
        boolean useBenchGen = mode.equals("bench") && fixture.isEmpty();
        if (fixture.isEmpty() && mode.equals("verify")) {
            fixture = "../fixtures/payload-tiny.bin";
        }
        byte[] slice;
        if (useBenchGen) {
            slice = new byte[maxb];
            int v = 0x11;
            for (int i = 0; i < maxb; i++) {
                slice[i] = (byte) v;
                v = (v + 131) & 0xff;
            }
        } else {
            byte[] data = new byte[maxb];
            int n;
            try (FileInputStream fis = new FileInputStream(fixture)) {
                n = fis.read(data);
            }
            if (n < 0) n = 0;
            slice = new byte[n];
            System.arraycopy(data, 0, slice, 0, n);
        }
        List<Byte> comp = compress(slice);
        byte[] back = decompress(comp, slice.length);
        for (int j = 0; j < slice.length; j++) {
            if (back[j] != slice[j]) System.exit(2);
        }
        CRC32 crc32 = new CRC32();
        crc32.update(slice);
        long crc = crc32.getValue() & 0xffffffffL;
        long ratio = (comp.size() * 1_000_000L) / Math.max(1, slice.length);
        long h = FNV_OFFSET;
        h = fnv1a64U64(h, slice.length);
        h = fnv1a64U64(h, comp.size());
        h = fnv1a64U64(h, crc);
        System.out.printf(
                "RESULT version=1 program=17-lz77-compress mode=%s bytes=%d ratio_ppm=%d crc32=%08x checksum=%016x%n",
                mode, slice.length, (int) ratio, crc, h);
    }
}
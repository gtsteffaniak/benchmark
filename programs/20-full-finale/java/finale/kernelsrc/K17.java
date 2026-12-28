package finale.kernelsrc;

import finale.Fnv;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.UncheckedIOException;
import java.nio.file.Files;
import java.util.Arrays;
import java.util.zip.CRC32;

/** 17-lz77-compress */
public final class K17 {
    private static final int WINDOW = 4096;
    private static final int LOOK = 16;

    private K17() {}

    private static byte[] compress(byte[] data) {
        ByteArrayOutputStream out = new ByteArrayOutputStream();
        int i = 0;
        while (i < data.length) {
            int bestLen = 0, bestDist = 0;
            for (int j = Math.max(0, i - WINDOW); j < i; j++) {
                int length = 0;
                while (length < LOOK && i + length < data.length && data[j + length] == data[i + length]) length++;
                if (length > bestLen) {
                    bestLen = length;
                    bestDist = i - j;
                }
            }
            if (bestLen >= 3) {
                out.write(bestDist >> 8);
                out.write(bestDist);
                out.write(bestLen);
                i += bestLen;
            } else {
                out.write(0);
                out.write(data[i++]);
            }
        }
        return out.toByteArray();
    }

    private static byte[] decompress(byte[] comp, int origLen) {
        byte[] out = new byte[origLen];
        int o = 0;
        int i = 0;
        while (i < comp.length && o < origLen) {
            if (comp[i] == 0) {
                out[o++] = comp[i + 1];
                i += 2;
            } else {
                int dist = ((comp[i] & 0xff) << 8) | (comp[i + 1] & 0xff);
                int len = comp[i + 2] & 0xff;
                i += 3;
                for (int k = 0; k < len; k++, o++) out[o] = out[o - dist];
            }
        }
        return out;
    }

    public static long checksum() {
        int maxBytes = Support.workload("max_bytes", 524_288);
        byte[] data;
        try (InputStream in =
                Files.newInputStream(Support.fixture("../../17-lz77-compress/fixtures/payload-tiny.bin"))) {
            data = in.readNBytes(maxBytes);
        } catch (IOException e) {
            throw new UncheckedIOException(e);
        }
        byte[] comp = compress(data);
        if (!Arrays.equals(decompress(comp, data.length), data)) {
            throw new IllegalStateException("lz77 round trip mismatch");
        }
        CRC32 crc = new CRC32();
        crc.update(data);
        long h = Fnv.OFFSET;
        h = Fnv.u64(h, data.length);
        h = Fnv.u64(h, comp.length);
        return Fnv.u64(h, crc.getValue());
    }
}

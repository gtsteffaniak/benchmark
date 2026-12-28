import java.io.BufferedReader;
import java.io.File;
import java.io.FileInputStream;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.util.ArrayList;
import java.util.Collections;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

public class Main {
    static final long FNV_OFFSET = 0xcbf29ce484222325L;
    static final long FNV_PRIME = 0x100000001b3L;

    static long fnv1a64U64(long h, long x) {
        h ^= x;
        for (int shift = 0; shift < 64; shift += 8) {
            h ^= (x >>> shift) & 0xffL;
            h *= FNV_PRIME;
        }
        return h;
    }

    static long fnv1a64Bytes(String s) {
        long h = FNV_OFFSET;
        byte[] data = s.getBytes(StandardCharsets.UTF_8);
        for (byte b : data) {
            h ^= (b & 0xffL);
            h *= FNV_PRIME;
        }
        return h;
    }

    public static void main(String[] args) throws Exception {
        String mode = "verify";
        for (String a : args) {
            if (a.startsWith("--mode=")) mode = a.substring(7);
        }
        if (!mode.equals("verify") && !mode.equals("bench")) mode = "verify";
        int maxFiles = mode.equals("bench") ? 2000 : 50;
        int maxQ = mode.equals("bench") ? 500 : 25;
        String corpus = System.getenv("BENCH_FIXTURE");
        String qpath;
        if (mode.equals("bench")) {
            if (corpus == null || corpus.isEmpty()) corpus = "../fixtures/corpus-full";
            qpath = "../fixtures/queries-full.txt";
        } else {
            if (corpus == null || corpus.isEmpty()) corpus = "../fixtures/corpus-tiny";
            qpath = "../fixtures/queries-tiny.txt";
        }
        File dir = new File(corpus);
        File[] files = dir.listFiles();
        List<String> names = new ArrayList<>();
        if (files != null) {
            for (File f : files) {
                if (f.isFile()) names.add(f.getName());
            }
        }
        Collections.sort(names);
        if (names.size() > maxFiles) names = names.subList(0, maxFiles);

        Map<String, Integer> index = new HashMap<>();
        for (String fn : names) {
            String text = Files.readString(new File(corpus, fn).toPath(), StandardCharsets.UTF_8).toLowerCase();
            for (String tok : text.split("\\s+")) {
                if (tok.isEmpty()) continue;
                index.put(tok, index.getOrDefault(tok, 0) + 1);
            }
        }

        long h = FNV_OFFSET;
        try (BufferedReader br = new BufferedReader(new InputStreamReader(new FileInputStream(qpath), StandardCharsets.UTF_8))) {
            String line;
            for (int i = 0; (line = br.readLine()) != null && i < maxQ; i++) {
                String q = line.trim().toLowerCase();
                int score = 0;
                for (String t : q.split("\\s+")) {
                    if (t.isEmpty()) continue;
                    score += index.getOrDefault(t, 0);
                }
                h = fnv1a64Bytes(q);
                h = fnv1a64U64(h, score);
            }
        }
        System.out.printf(
                "RESULT version=1 program=16-file-indexer-search mode=%s files=%d queries=%d checksum=%016x%n",
                mode, names.size(), maxQ, h);
    }
}
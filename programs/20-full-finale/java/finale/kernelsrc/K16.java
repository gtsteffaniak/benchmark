package finale.kernelsrc;

import finale.Fnv;
import java.io.IOException;
import java.io.UncheckedIOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.stream.Stream;

/** 16-file-indexer-search */
public final class K16 {
    private K16() {}

    private static List<Path> corpus(Path dir, int maxFiles) {
        try (Stream<Path> entries = Files.list(dir)) {
            return entries.filter(Files::isRegularFile).sorted().limit(maxFiles).toList();
        } catch (IOException e) {
            throw new UncheckedIOException(e);
        }
    }

    public static long checksum() {
        int maxFiles = Support.workload("files", 50);
        int maxQueries = Support.workload("queries", 25);
        Map<String, Integer> index = new HashMap<>();
        for (Path file : corpus(Support.fixture("../../16-file-indexer-search/fixtures/corpus-tiny"), maxFiles)) {
            for (String tok : Support.fields(Support.read(file).toLowerCase())) {
                index.merge(tok, 1, Integer::sum);
            }
        }
        List<String> queries =
                Support.lines(Path.of("../../16-file-indexer-search/fixtures/queries-tiny.txt"));
        long h = Fnv.OFFSET;
        for (int i = 0; i < queries.size() && i < maxQueries; i++) {
            String q = queries.get(i).trim().toLowerCase();
            long score = 0;
            for (String t : Support.fields(q)) score += index.getOrDefault(t, 0);
            h = Fnv.u64(Support.fnv(q), score);
        }
        return h;
    }
}

package finale.kernelsrc;

import finale.Fnv;
import java.io.IOException;
import java.io.UncheckedIOException;
import java.net.InetAddress;
import java.net.ServerSocket;
import java.net.Socket;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

/** 13-concurrent-http-server */
public final class K13 {
    private static final byte[] REQUEST =
            "GET /bench HTTP/1.1\r\nHost: localhost\r\n\r\n".getBytes(StandardCharsets.UTF_8);
    private static final byte[] RESPONSE =
            "HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nok".getBytes(StandardCharsets.UTF_8);

    private K13() {}

    private static void handle(Socket conn) {
        try (conn) {
            conn.getInputStream().read(new byte[4096]);
            conn.getOutputStream().write(RESPONSE);
        } catch (IOException ignored) {
        }
    }

    private static void accept(ServerSocket server) {
        while (!server.isClosed()) {
            try {
                Socket conn = server.accept();
                new Thread(() -> handle(conn)).start();
            } catch (IOException ignored) {
            }
        }
    }

    private static void client(int port, int count, long[] ok, long[] hash, int idx) {
        hash[idx] = Fnv.OFFSET;
        for (int i = 0; i < count; i++) {
            try (Socket s = new Socket(InetAddress.getLoopbackAddress(), port)) {
                s.getOutputStream().write(REQUEST);
                byte[] data = s.getInputStream().readNBytes(256);
                if (new String(data, StandardCharsets.ISO_8859_1).contains("ok")) ok[idx]++;
                hash[idx] = Support.fnv(data);
            } catch (IOException ignored) {
            }
        }
    }

    public static long checksum() {
        int clients = Support.workload("clients", 8);
        int requests = Support.workload("requests", 200);
        long[] ok = new long[clients];
        long[] hash = new long[clients];
        try (ServerSocket server = new ServerSocket(0, 128, InetAddress.getLoopbackAddress())) {
            Thread acceptor = new Thread(() -> accept(server));
            acceptor.setDaemon(true);
            acceptor.start();

            int port = server.getLocalPort();
            List<Thread> threads = new ArrayList<>(clients);
            for (int i = 0; i < clients; i++) {
                int idx = i;
                int count = requests / clients + (i < requests % clients ? 1 : 0);
                Thread t = new Thread(() -> client(port, count, ok, hash, idx));
                t.start();
                threads.add(t);
            }
            Support.join(threads);
        } catch (IOException e) {
            throw new UncheckedIOException(e);
        }

        long h = Fnv.OFFSET;
        for (int i = 0; i < clients; i++) {
            h = Fnv.u64(h, ok[i]);
            h ^= hash[i];
        }
        return h;
    }
}

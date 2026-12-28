import java.io.InputStream;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.net.ServerSocket;
import java.net.Socket;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.atomic.AtomicBoolean;

public class Main {
    static final long FNV_OFFSET = 0xcbf29ce484222325L;
    static final long FNV_PRIME = 0x100000001b3L;
    static final byte[] RESP = "HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nok".getBytes(StandardCharsets.UTF_8);

    static long fnv1a64U64(long h, long x) {
        h ^= x;
        for (int shift = 0; shift < 64; shift += 8) {
            h ^= (x >>> shift) & 0xffL;
            h *= FNV_PRIME;
        }
        return h;
    }

    static long fnv1a64Bytes(byte[] data) {
        long h = FNV_OFFSET;
        for (byte b : data) {
            h ^= (b & 0xffL);
            h *= FNV_PRIME;
        }
        return h;
    }

    static class Result {
        int ok;
        long hh;
    }

    static void handle(Socket conn) {
        try (Socket c = conn) {
            InputStream in = c.getInputStream();
            OutputStream out = c.getOutputStream();
            byte[] buf = new byte[4096];
            in.read(buf);
            out.write(RESP);
        } catch (Exception ignored) {
        }
    }

    static Result clientTask(String host, int port, int count) throws Exception {
        Result r = new Result();
        r.hh = FNV_OFFSET;
        byte[] req = "GET /bench HTTP/1.1\r\nHost: localhost\r\n\r\n".getBytes(StandardCharsets.UTF_8);
        for (int i = 0; i < count; i++) {
            try (Socket s = new Socket()) {
                s.connect(new InetSocketAddress(host, port), 5000);
                s.getOutputStream().write(req);
                byte[] data = new byte[256];
                int n = s.getInputStream().read(data);
                if (n < 0) n = 0;
                byte[] slice = new byte[n];
                System.arraycopy(data, 0, slice, 0, n);
                String body = new String(slice, StandardCharsets.ISO_8859_1);
                if (body.contains("ok")) r.ok++;
                r.hh = fnv1a64Bytes(slice);
            } catch (Exception ignored) {
            }
        }
        return r;
    }

    public static void main(String[] args) throws Exception {
        String mode = "verify";
        for (String a : args) {
            if (a.startsWith("--mode=")) mode = a.substring(7);
        }
        if (!mode.equals("verify") && !mode.equals("bench")) mode = "verify";
        int clients = mode.equals("bench") ? 32 : 8;
        int requests = mode.equals("bench") ? 4000 : 200;
        int per = requests / clients;
        int extra = requests % clients;

        ServerSocket srv = new ServerSocket();
        srv.setReuseAddress(true);
        srv.bind(new InetSocketAddress("127.0.0.1", 0));
        int port = srv.getLocalPort();
        AtomicBoolean stop = new AtomicBoolean(false);
        Thread acceptor = new Thread(() -> {
            while (!stop.get()) {
                try {
                    srv.setSoTimeout(500);
                    Socket c = srv.accept();
                    new Thread(() -> handle(c), "h").start();
                } catch (Exception ignored) {
                }
            }
        });
        acceptor.setDaemon(true);
        acceptor.start();

        List<Thread> threads = new ArrayList<>();
        Result[] results = new Result[clients];
        for (int i = 0; i < clients; i++) {
            int nreq = per + (i < extra ? 1 : 0);
            int idx = i;
            Thread t = new Thread(() -> {
                try {
                    results[idx] = clientTask("127.0.0.1", port, nreq);
                } catch (Exception e) {
                    results[idx] = new Result();
                }
            });
            t.start();
            threads.add(t);
        }
        for (Thread t : threads) t.join();
        stop.set(true);
        srv.close();
        acceptor.join(1000);

        int totalOk = 0;
        long h = FNV_OFFSET;
        for (Result r : results) {
            totalOk += r.ok;
            h = fnv1a64U64(h, r.ok);
            h ^= r.hh;
        }
        System.out.printf(
                "RESULT version=1 program=13-concurrent-http-server mode=%s clients=%d requests=%d ok=%d checksum=%016x%n",
                mode, clients, requests, totalOk, h);
    }
}
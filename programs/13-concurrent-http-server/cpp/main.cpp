#include <arpa/inet.h>
#include <cstdint>
#include <cstdio>
#include <cstring>
#include <netinet/in.h>
#include <pthread.h>
#include <sys/socket.h>
#include <unistd.h>
#include <atomic>
#include <string>
#include <thread>
#include <vector>

static const uint64_t FNV_OFFSET = 0xcbf29ce484222325ULL;
static const uint64_t FNV_PRIME = 0x100000001b3ULL;
static const char RESP[] = "HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nok";

static uint64_t fnv1a64_u64(uint64_t h, uint64_t x) {
    h ^= x;
    for (int shift = 0; shift < 64; shift += 8) {
        uint8_t b = (x >> shift) & 0xff;
        h ^= (uint64_t)b;
        h *= FNV_PRIME;
    }
    return h;
}

static uint64_t fnv1a64_bytes_fresh(const char* data, size_t n) {
    uint64_t h = FNV_OFFSET;
    for (size_t i = 0; i < n; i++) {
        h ^= (uint64_t)(unsigned char)data[i];
        h *= FNV_PRIME;
    }
    return h;
}

static bool contains_ok(const char* data, ssize_t n) {
    for (ssize_t i = 0; i + 1 < n; i++) {
        if (data[i] == 'o' && data[i + 1] == 'k') return true;
    }
    return false;
}

static void handle_client(int fd) {
    char buf[4096];
    recv(fd, buf, sizeof(buf), 0);
    send(fd, RESP, sizeof(RESP) - 1, 0);
    close(fd);
}

struct ClientRes { int ok; uint64_t h; };

static ClientRes client_task(const char* host, int port, int count) {
    uint64_t h = FNV_OFFSET;
    int ok = 0;
    char req[] = "GET /bench HTTP/1.1\r\nHost: localhost\r\n\r\n";
    for (int i = 0; i < count; i++) {
        int s = socket(AF_INET, SOCK_STREAM, 0);
        sockaddr_in addr{};
        addr.sin_family = AF_INET;
        addr.sin_port = htons(port);
        inet_pton(AF_INET, host, &addr.sin_addr);
        if (connect(s, (sockaddr*)&addr, sizeof(addr)) != 0) {
            close(s);
            continue;
        }
        send(s, req, sizeof(req) - 1, 0);
        char data[256];
        ssize_t n = recv(s, data, sizeof(data), 0);
        close(s);
        if (n > 0) {
            if (contains_ok(data, n)) ok++;
            h = fnv1a64_bytes_fresh(data, (size_t)n);
        }
    }
    return {ok, h};
}

int main(int argc, char** argv) {
    std::string mode = "verify";
    for (int i = 1; i < argc; i++) {
        std::string a = argv[i];
        if (a.rfind("--mode=", 0) == 0) mode = a.substr(7);
    }
    int clients = (mode == "bench") ? 32 : 8;
    int requests = (mode == "bench") ? 4000 : 200;
    int srv = socket(AF_INET, SOCK_STREAM, 0);
    int yes = 1;
    setsockopt(srv, SOL_SOCKET, SO_REUSEADDR, &yes, sizeof(yes));
    sockaddr_in bind_addr{};
    bind_addr.sin_family = AF_INET;
    bind_addr.sin_addr.s_addr = htonl(INADDR_LOOPBACK);
    bind_addr.sin_port = 0;
    bind(srv, (sockaddr*)&bind_addr, sizeof(bind_addr));
    listen(srv, 128);
    sockaddr_in actual{};
    socklen_t alen = sizeof(actual);
    getsockname(srv, (sockaddr*)&actual, &alen);
    int port = ntohs(actual.sin_port);
    std::atomic<bool> stop{false};
    std::thread accept_thr([&]() {
        while (!stop.load()) {
            fd_set fds;
            FD_ZERO(&fds);
            FD_SET(srv, &fds);
            timeval tv{0, 500000};
            int r = select(srv + 1, &fds, nullptr, nullptr, &tv);
            if (r > 0) {
                int c = accept(srv, nullptr, nullptr);
                if (c >= 0) std::thread(handle_client, c).detach();
            }
        }
    });
    int per = requests / clients;
    int extra = requests % clients;
    std::vector<ClientRes> results(clients);
    std::vector<std::thread> threads;
    for (int i = 0; i < clients; i++) {
        int nreq = per + (i < extra ? 1 : 0);
        threads.emplace_back([&, i, nreq]() { results[i] = client_task("127.0.0.1", port, nreq); });
    }
    for (auto& t : threads) t.join();
    stop.store(true);
    accept_thr.join();
    close(srv);
    int total_ok = 0;
    uint64_t h = FNV_OFFSET;
    for (auto& r : results) {
        total_ok += r.ok;
        h = fnv1a64_u64(h, (uint64_t)r.ok);
        h ^= r.h;
    }
    std::printf("RESULT version=1 program=13-concurrent-http-server mode=%s clients=%d requests=%d ok=%d checksum=%016llx\n",
                mode.c_str(), clients, requests, total_ok, (unsigned long long)h);
}
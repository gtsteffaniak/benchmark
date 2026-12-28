#include "fnv.hpp"
#include "kernels.hpp"
#include <arpa/inet.h>
#include <atomic>
#include <netinet/in.h>
#include <sys/select.h>
#include <sys/socket.h>
#include <thread>
#include <unistd.h>
#include <vector>

namespace {

const char RESP[] = "HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nok";

bool contains_ok(const char *data, ssize_t n) {
    for (ssize_t i = 0; i + 1 < n; i++) {
        if (data[i] == 'o' && data[i + 1] == 'k') return true;
    }
    return false;
}

void handle_client(int fd) {
    char buf[4096];
    recv(fd, buf, sizeof(buf), 0);
    send(fd, RESP, sizeof(RESP) - 1, MSG_NOSIGNAL);
    close(fd);
}

struct ClientRes { int ok; uint64_t h; };

ClientRes client_task(const char *host, int port, int count) {
    uint64_t h = FNV_OFFSET;
    int ok = 0;
    char req[] = "GET /bench HTTP/1.1\r\nHost: localhost\r\n\r\n";
    for (int i = 0; i < count; i++) {
        int s = socket(AF_INET, SOCK_STREAM, 0);
        sockaddr_in addr{};
        addr.sin_family = AF_INET;
        addr.sin_port = htons(port);
        inet_pton(AF_INET, host, &addr.sin_addr);
        if (connect(s, (sockaddr *)&addr, sizeof(addr)) != 0) {
            close(s);
            continue;
        }
        send(s, req, sizeof(req) - 1, MSG_NOSIGNAL);
        char data[256];
        ssize_t n = recv(s, data, sizeof(data), 0);
        close(s);
        if (n > 0) {
            if (contains_ok(data, n)) ok++;
            h = fnv_bytes(reinterpret_cast<const uint8_t *>(data), (size_t)n);
        }
    }
    return {ok, h};
}

} // namespace

uint64_t k13_checksum() {
    constexpr int clients = 8;
    constexpr int requests = 200;
    int srv = socket(AF_INET, SOCK_STREAM, 0);
    int yes = 1;
    setsockopt(srv, SOL_SOCKET, SO_REUSEADDR, &yes, sizeof(yes));
    sockaddr_in bind_addr{};
    bind_addr.sin_family = AF_INET;
    bind_addr.sin_addr.s_addr = htonl(INADDR_LOOPBACK);
    bind_addr.sin_port = 0;
    bind(srv, (sockaddr *)&bind_addr, sizeof(bind_addr));
    listen(srv, 128);
    sockaddr_in actual{};
    socklen_t alen = sizeof(actual);
    getsockname(srv, (sockaddr *)&actual, &alen);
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
    for (auto &t : threads) t.join();
    stop.store(true);
    accept_thr.join();
    close(srv);
    uint64_t h = FNV_OFFSET;
    for (auto &r : results) {
        h = fnv_u64(h, (uint64_t)r.ok);
        h ^= r.h;
    }
    return h;
}

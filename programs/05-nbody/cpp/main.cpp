#include <cmath>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <string>
#include <vector>

static const uint64_t FNV_OFFSET = 0xcbf29ce484222325ULL;
static const uint64_t FNV_PRIME = 0x100000001b3ULL;
static const double DT = 0.01;
static const double G = 6.67430e-11;

static uint64_t fnv1a64_float(uint64_t h, double x) {
    uint64_t bits;
    std::memcpy(&bits, &x, sizeof(bits));
    h ^= bits;
    for (int shift = 0; shift < 64; shift += 8) {
        uint8_t b = (uint8_t)((bits >> shift) & 0xff);
        h ^= (uint64_t)b;
        h *= FNV_PRIME;
    }
    return h;
}

static bool workload_i64(const char *key, int64_t &out) {
    const char *raw = std::getenv("BENCH_WORKLOAD");
    if (!raw || !*raw) return false;
    std::string s(raw);
    std::string pat = std::string("\"") + key + "\"";
    size_t idx = s.find(pat);
    if (idx == std::string::npos) return false;
    size_t i = idx + pat.size();
    while (i < s.size() && (s[i] == ' ' || s[i] == '\t')) i++;
    if (i >= s.size() || s[i] != ':') return false;
    i++;
    while (i < s.size() && (s[i] == ' ' || s[i] == '\t')) i++;
    char *end = nullptr;
    double v = std::strtod(s.c_str() + i, &end);
    if (end == s.c_str() + i) return false;
    out = (int64_t)v;
    return true;
}

static double energy(const std::vector<std::vector<double>> &pos,
                     const std::vector<std::vector<double>> &vel,
                     const std::vector<double> &mass) {
    int n = (int)mass.size();
    double e = 0.0;
    for (int i = 0; i < n; i++) {
        e += 0.5 * mass[i] * (vel[i][0] * vel[i][0] + vel[i][1] * vel[i][1] + vel[i][2] * vel[i][2]);
    }
    for (int i = 0; i < n; i++) {
        for (int j = i + 1; j < n; j++) {
            double dx = pos[j][0] - pos[i][0];
            double dy = pos[j][1] - pos[i][1];
            double dz = pos[j][2] - pos[i][2];
            double dist = std::sqrt(dx * dx + dy * dy + dz * dz + 1e-9);
            e -= G * mass[i] * mass[j] / dist;
        }
    }
    return e;
}

static void step_bodies(std::vector<std::vector<double>> &pos,
                        std::vector<std::vector<double>> &vel,
                        const std::vector<double> &mass) {
    int n = (int)mass.size();
    std::vector<double> ax(n, 0.0), ay(n, 0.0), az(n, 0.0);
    for (int i = 0; i < n; i++) {
        for (int j = 0; j < n; j++) {
            if (i == j) continue;
            double dx = pos[j][0] - pos[i][0];
            double dy = pos[j][1] - pos[i][1];
            double dz = pos[j][2] - pos[i][2];
            double dist2 = dx * dx + dy * dy + dz * dz + 1e-9;
            double dist = std::sqrt(dist2);
            double f = G * mass[j] / (dist2 * dist);
            ax[i] += f * dx;
            ay[i] += f * dy;
            az[i] += f * dz;
        }
    }
    for (int i = 0; i < n; i++) {
        vel[i][0] += ax[i] * DT;
        vel[i][1] += ay[i] * DT;
        vel[i][2] += az[i] * DT;
        pos[i][0] += vel[i][0] * DT;
        pos[i][1] += vel[i][1] * DT;
        pos[i][2] += vel[i][2] * DT;
    }
}

int main(int argc, char **argv) {
    std::string mode = "verify";
    for (int i = 1; i < argc; i++) {
        std::string a = argv[i];
        if (a.rfind("--mode=", 0) == 0) mode = a.substr(7);
    }
    if (mode != "verify" && mode != "bench") mode = "verify";
    int64_t bodies = 5;
    int64_t steps = (mode == "bench") ? 10000000 : 100000;
    int64_t ov = 0;
    if (workload_i64("bodies", ov)) bodies = ov;
    if (workload_i64("steps", ov)) steps = ov;

    int nb = (int)bodies;
    std::vector<std::vector<double>> pos(nb, std::vector<double>(3));
    std::vector<std::vector<double>> vel(nb, std::vector<double>(3));
    std::vector<double> mass(nb);
    for (int i = 0; i < nb; i++) {
        mass[i] = 1.0 + (double)i * 0.3;
        pos[i][0] = (double)i * 1.5;
        pos[i][1] = (double)i * 0.7;
        pos[i][2] = (double)i * -0.2;
        vel[i][0] = 0.1 * (double)i;
        vel[i][1] = -0.05 * (double)i;
        vel[i][2] = 0.02;
    }
    uint64_t h = FNV_OFFSET;
    for (int64_t s = 0; s < steps; s++) {
        if (s % 1000 == 0) h = fnv1a64_float(h, energy(pos, vel, mass));
        step_bodies(pos, vel, mass);
    }
    h = fnv1a64_float(h, energy(pos, vel, mass));
    std::printf("RESULT version=1 program=05-nbody mode=%s bodies=%lld steps=%lld energy_checksum=%016llx\n",
                mode.c_str(), (long long)bodies, (long long)steps, (unsigned long long)h);
    return 0;
}

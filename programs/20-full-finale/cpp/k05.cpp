#include "fnv.hpp"
#include "kernels.hpp"
#include <cmath>
#include <cstring>
#include <vector>

namespace {

const double DT = 0.01;
const double G = 6.67430e-11;

uint64_t fnv1a64_float(uint64_t h, double x) {
    uint64_t bits;
    std::memcpy(&bits, &x, sizeof(bits));
    return fnv_u64(h, bits);
}

double energy(const std::vector<std::vector<double>> &pos,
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

void step_bodies(std::vector<std::vector<double>> &pos,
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

} // namespace

uint64_t k05_checksum() {
    constexpr int bodies = 5;
    constexpr int64_t steps = 100000;
    std::vector<std::vector<double>> pos(bodies, std::vector<double>(3));
    std::vector<std::vector<double>> vel(bodies, std::vector<double>(3));
    std::vector<double> mass(bodies);
    for (int i = 0; i < bodies; i++) {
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
    return fnv1a64_float(h, energy(pos, vel, mass));
}

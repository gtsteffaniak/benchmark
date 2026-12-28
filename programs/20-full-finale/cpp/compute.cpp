#include "compute.hpp"
#include <vector>
uint64_t warm_matrix(int n) {
    if (n < 8) n = 8;
    std::vector<std::vector<int>> a(n, std::vector<int>(n));
    std::vector<std::vector<int>> b(n, std::vector<int>(n));
    std::vector<std::vector<int>> c(n, std::vector<int>(n));
    for (int i = 0; i < n; i++) {
        for (int j = 0; j < n; j++) {
            a[i][j] = (i * 31 + j) % 97;
            b[i][j] = (j * 17 + i) % 89;
        }
    }
    int sum = 0;
    for (int i = 0; i < n; i++) {
        for (int k = 0; k < n; k++) {
            for (int j = 0; j < n; j++) {
                c[i][j] += a[i][k] * b[k][j];
            }
        }
        for (int j = 0; j < n; j++) sum += c[i][j];
    }
    return (uint64_t)sum;
}

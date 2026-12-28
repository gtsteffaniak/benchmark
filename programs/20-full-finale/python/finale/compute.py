def warm_matrix(n: int) -> int:
    if n < 8:
        n = 8
    a = [[(i * 31 + j) % 97 for j in range(n)] for i in range(n)]
    b = [[(j * 17 + i) % 89 for j in range(n)] for i in range(n)]
    c = [[0] * n for _ in range(n)]
    total = 0
    for i in range(n):
        for k in range(n):
            aik = a[i][k]
            for j in range(n):
                c[i][j] += aik * b[k][j]
        total += sum(c[i])
    return total

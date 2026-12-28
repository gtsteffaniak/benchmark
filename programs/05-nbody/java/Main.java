public class Main {
    static final long FNV_OFFSET = 0xcbf29ce484222325L;
    static final long FNV_PRIME = 0x100000001b3L;
    static final double DT = 0.01;
    static final double G = 6.67430e-11;

    static long fnv1a64Float(long h, double x) {
        long bits = Double.doubleToRawLongBits(x);
        h ^= bits;
        for (int shift = 0; shift < 64; shift += 8) {
            long b = (bits >>> shift) & 0xffL;
            h ^= b;
            h *= FNV_PRIME;
        }
        return h;
    }

    static Long workloadLong(String key) {
        String raw = System.getenv("BENCH_WORKLOAD");
        if (raw == null || raw.isEmpty()) return null;
        String pat = "\"" + key + "\"";
        int idx = raw.indexOf(pat);
        if (idx < 0) return null;
        int i = idx + pat.length();
        while (i < raw.length() && (raw.charAt(i) == ' ' || raw.charAt(i) == '\t')) i++;
        if (i >= raw.length() || raw.charAt(i) != ':') return null;
        i++;
        while (i < raw.length() && (raw.charAt(i) == ' ' || raw.charAt(i) == '\t')) i++;
        int start = i;
        if (i < raw.length() && (raw.charAt(i) == '-' || raw.charAt(i) == '+')) i++;
        while (i < raw.length()) {
            char c = raw.charAt(i);
            if ((c >= '0' && c <= '9') || c == '.') i++;
            else break;
        }
        if (i == start) return null;
        try {
            return (long) Double.parseDouble(raw.substring(start, i));
        } catch (NumberFormatException e) {
            return null;
        }
    }

    static double energy(double[][] pos, double[][] vel, double[] mass) {
        int n = mass.length;
        double e = 0.0;
        for (int i = 0; i < n; i++) {
            e += 0.5 * mass[i] * (vel[i][0] * vel[i][0] + vel[i][1] * vel[i][1] + vel[i][2] * vel[i][2]);
        }
        for (int i = 0; i < n; i++) {
            for (int j = i + 1; j < n; j++) {
                double dx = pos[j][0] - pos[i][0];
                double dy = pos[j][1] - pos[i][1];
                double dz = pos[j][2] - pos[i][2];
                double dist = Math.sqrt(dx * dx + dy * dy + dz * dz + 1e-9);
                e -= G * mass[i] * mass[j] / dist;
            }
        }
        return e;
    }

    static void stepBodies(double[][] pos, double[][] vel, double[] mass) {
        int n = mass.length;
        double[] ax = new double[n];
        double[] ay = new double[n];
        double[] az = new double[n];
        for (int i = 0; i < n; i++) {
            for (int j = 0; j < n; j++) {
                if (i == j) continue;
                double dx = pos[j][0] - pos[i][0];
                double dy = pos[j][1] - pos[i][1];
                double dz = pos[j][2] - pos[i][2];
                double dist2 = dx * dx + dy * dy + dz * dz + 1e-9;
                double dist = Math.sqrt(dist2);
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

    public static void main(String[] args) {
        String mode = "verify";
        for (String a : args) {
            if (a.startsWith("--mode=")) mode = a.substring(7);
        }
        if (!mode.equals("verify") && !mode.equals("bench")) mode = "verify";
        long bodies = 5;
        long steps = mode.equals("bench") ? 10000000L : 100000L;
        Long ov = workloadLong("bodies");
        if (ov != null) bodies = ov;
        ov = workloadLong("steps");
        if (ov != null) steps = ov;

        int nb = (int) bodies;
        double[][] pos = new double[nb][3];
        double[][] vel = new double[nb][3];
        double[] mass = new double[nb];
        for (int i = 0; i < nb; i++) {
            mass[i] = 1.0 + i * 0.3;
            pos[i][0] = i * 1.5;
            pos[i][1] = i * 0.7;
            pos[i][2] = i * -0.2;
            vel[i][0] = 0.1 * i;
            vel[i][1] = -0.05 * i;
            vel[i][2] = 0.02;
        }
        long h = FNV_OFFSET;
        for (long s = 0; s < steps; s++) {
            if (s % 1000 == 0) h = fnv1a64Float(h, energy(pos, vel, mass));
            stepBodies(pos, vel, mass);
        }
        h = fnv1a64Float(h, energy(pos, vel, mass));
        System.out.printf("RESULT version=1 program=05-nbody mode=%s bodies=%d steps=%d energy_checksum=%016x%n",
                mode, bodies, steps, h);
    }
}

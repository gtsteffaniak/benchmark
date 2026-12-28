package finale.kernelsrc;

import finale.Fnv;

/** 05-nbody */
public final class K05 {
    private static final double DT = 0.01;
    private static final double G = 6.67430e-11;

    private K05() {}

    private static double energy(double[][] pos, double[][] vel, double[] mass) {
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

    private static void step(double[][] pos, double[][] vel, double[] mass) {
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

    public static long checksum() {
        int bodies = Support.workload("bodies", 5);
        int steps = Support.workload("steps", 100_000);
        double[][] pos = new double[bodies][];
        double[][] vel = new double[bodies][];
        double[] mass = new double[bodies];
        for (int i = 0; i < bodies; i++) {
            mass[i] = 1.0 + i * 0.3;
            pos[i] = new double[] {i * 1.5, i * 0.7, i * -0.2};
            vel[i] = new double[] {0.1 * i, -0.05 * i, 0.02};
        }
        long h = Fnv.OFFSET;
        for (int s = 0; s < steps; s++) {
            if (s % 1000 == 0) h = Fnv.u64(h, Double.doubleToRawLongBits(energy(pos, vel, mass)));
            step(pos, vel, mass);
        }
        return Fnv.u64(h, Double.doubleToRawLongBits(energy(pos, vel, mass)));
    }
}

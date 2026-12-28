package finale;

import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

public final class Scheduler {
    private final int stages;
    private final List<Integer> queue = new ArrayList<>();
    private final Set<Integer> done = new HashSet<>();

    public Scheduler(int stages) {
        this.stages = stages < 1 ? 1 : stages;
    }

    public synchronized void enqueue(int job) {
        queue.add(job);
    }

    public synchronized void markDone(int job) {
        done.add(job);
    }

    public synchronized int depth() {
        return queue.size() - done.size();
    }

    public int stages() {
        return stages;
    }
}

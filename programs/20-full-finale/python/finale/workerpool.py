import threading


class Pool:
    def __init__(self, workers: int):
        self.workers = workers if workers >= 1 else 1

    def run(self, jobs):
        if not jobs:
            return []
        out = []
        lock = threading.Lock()
        next_i = 0

        def worker():
            nonlocal next_i
            while True:
                with lock:
                    if next_i >= len(jobs):
                        return
                    i = next_i
                    next_i += 1
                item = jobs[i]()
                with lock:
                    out.append(item)

        threads = [threading.Thread(target=worker) for _ in range(self.workers)]
        for t in threads:
            t.start()
        for t in threads:
            t.join()
        return out

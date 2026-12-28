import threading


class Scheduler:
    def __init__(self, stages: int):
        self.stages = stages if stages >= 1 else 1
        self._mu = threading.Lock()
        self._queue = []
        self._done = set()

    def enqueue(self, job: int) -> None:
        with self._mu:
            self._queue.append(job)

    def mark_done(self, job: int) -> None:
        with self._mu:
            self._done.add(job)

    def depth(self) -> int:
        with self._mu:
            return len(self._queue) - len(self._done)

use std::collections::HashSet;
use std::sync::Mutex;

pub struct Scheduler {
    stages: usize,
    inner: Mutex<Inner>,
}

struct Inner {
    queue: Vec<i32>,
    done: HashSet<i32>,
}

impl Scheduler {
    pub fn new(mut stages: usize) -> Self {
        if stages < 1 {
            stages = 1;
        }
        Scheduler {
            stages,
            inner: Mutex::new(Inner {
                queue: Vec::new(),
                done: HashSet::new(),
            }),
        }
    }

    pub fn enqueue(&self, job: i32) {
        self.inner.lock().unwrap().queue.push(job);
    }

    pub fn mark_done(&self, job: i32) {
        self.inner.lock().unwrap().done.insert(job);
    }

    pub fn depth(&self) -> usize {
        let g = self.inner.lock().unwrap();
        g.queue.len().saturating_sub(g.done.len())
    }

    pub fn stages(&self) -> usize {
        self.stages
    }
}

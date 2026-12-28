use std::sync::{Arc, Mutex};
use std::thread;

#[derive(Debug)]
pub struct ResultItem {
    pub id: i32,
    pub hash: u64,
}

pub struct Pool {
    workers: usize,
}

impl Pool {
    pub fn new(mut workers: usize) -> Self {
        if workers < 1 {
            workers = 1;
        }
        Pool { workers }
    }

    pub fn run<F>(&self, jobs: Vec<F>) -> Vec<ResultItem>
    where
        F: Fn() -> (i32, u64) + Send + Sync + 'static,
    {
        if jobs.is_empty() {
            return Vec::new();
        }
        let n = jobs.len();
        let queue = Arc::new(Mutex::new(jobs.into_iter().enumerate().collect::<Vec<_>>()));
        let out = Arc::new(Mutex::new(Vec::with_capacity(n)));
        let mut handles = Vec::new();
        for _ in 0..self.workers {
            let queue = Arc::clone(&queue);
            let out = Arc::clone(&out);
            handles.push(thread::spawn(move || loop {
                let item = {
                    let mut q = queue.lock().unwrap();
                    q.pop()
                };
                match item {
                    Some((_idx, job)) => {
                        let (id, hash) = job();
                        out.lock().unwrap().push(ResultItem { id, hash });
                    }
                    None => break,
                }
            }));
        }
        for h in handles {
            h.join().unwrap();
        }
        Arc::try_unwrap(out).unwrap().into_inner().unwrap()
    }
}

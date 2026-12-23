// 1. three levels of concurrency units:
//      thread - boundary for SYNCHRONOUS operations, managed by the OS
//      task   - boundary for ASYNC operations, managed by the runtime (executor)
//               concurrency works between tasks AND within a task (it switches between its futures)
//      future - the smallest unit, can be a tree of other futures
//
//    executor manages tasks, tasks manage futures
//
//    spawn_task is similar to thread::spawn on purpose: a task is a lightweight thread managed by the runtime

// 2. threads vs async:
//
//      threads: simpler model, "fire and forget" (run to completion, only the OS interrupts them),
//               cost memory per thread, and only exist if OS/hardware supports them (no OS in embedded = no threads)
//      async:   no thread per operation, works without an OS, but more complex

// 3. rules of thumb:
//      CPU-bound, very parallelizable (process chunks of data separately) -> threads
//      IO-bound, very concurrent (many sources, different rates)          -> async
//      need both -> use both, they work well together

// 4. they are complementary, not either/or:
//      trpl runtime is multithreaded by default, tasks can move between its threads (work stealing),
//      so the runtime itself needs threads AND tasks AND futures

// 5. common real-world mix: blocking work in a thread, results sent to async code through a channel
//    (example: video encoding in a thread, UI notified through an async channel)

use std::{thread, time::Duration};

fn main() {
    let (tx, mut rx) = trpl::channel();

    // blocking producer in a real OS thread
    thread::spawn(move || {
        for i in 1..11 {
            tx.send(i).unwrap();
            thread::sleep(Duration::from_secs(1));
        }
    });

    // async consumer
    trpl::block_on(async {
        while let Some(message) = rx.recv().await {
            println!("{message}");
        }
    });
}

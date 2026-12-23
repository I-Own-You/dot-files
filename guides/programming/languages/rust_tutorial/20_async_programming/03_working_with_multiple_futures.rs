// two ideas in this chapter:
//      1. blocking inside async blocks starves other futures (and how to fix it)
//      2. futures compose: you can build new async tools (timeout) from small ones

use std::future::Future;
use std::{thread, time::Duration};

use trpl::Either;

// 1. yielding control to the runtime
//
// 1.1 await point = the ONLY place where rust can pause an async block and give control back
//     to the runtime. everything between two await points is plain synchronous code
//     (careful: await gives control back only if the future is not ready(pending), 17.5 chapter)
//
// 1.2 so if an async block does long work without an await point, no other future can run
//     until it finishes. its called STARVATION: one future starves the others
//     (long calculation, big setup, an infinite loop without await, blocking call...)
//
// 1.3 thread::sleep vs trpl::sleep (this is the "blocking the thread" thing):
//      1. thread::sleep - blocks the whole OS thread, runtime cant do anything
//      2. trpl::sleep   - returns a future, you .await it, runtime runs other futures meanwhile
//
//     in the example below thread::sleep is used on purpose, it simulates slow blocking work
fn slow(name: &str, ms: u64) {
    thread::sleep(Duration::from_millis(ms));
    println!("'{name}' ran for {ms}ms");
}

// 1.4 what happens without await points between slow() calls (select finishes when "a" is done):
//
//      let a = async {
//          println!("'a' started.");
//          slow("a", 30);
//          slow("a", 10);
//          slow("a", 20);
//          trpl::sleep(Duration::from_millis(50)).await;   // first await point
//          println!("'a' finished.");
//      };
//      (b is the same with slow("b", 75/10/15/350))
//
//      output: a started, a x3, b started, b x4 (all of them!), a finished
//      no interleaving at all, "b" does ALL its work before "a" gets to finish
//
// 1.5 fix: put await points between the slow calls so they can swap
//     option 1: trpl::sleep(1ms).await   - works, but we dont want to sleep, we want progress
//               (timers have granularity: this one sleeps AT LEAST 1ms even for 1 nanosecond)
//     option 2: trpl::yield_now().await  - hands control back immediately, no timer
//               clearer intent and can be much faster than sleep
//
// 1.6 now they interleave: a started, a 30, b started, b 75, a 10, b 10, a 20, b 15, a finished
//     "a" still runs 30ms first because slow() is called before its first await
fn yield_demo() {
    trpl::block_on(async {
        let a = async {
            println!("'a' started.");
            slow("a", 30);
            trpl::yield_now().await;
            slow("a", 10);
            trpl::yield_now().await;
            slow("a", 20);
            trpl::yield_now().await;
            println!("'a' finished.");
        };

        let b = async {
            println!("'b' started.");
            slow("b", 75);
            trpl::yield_now().await;
            slow("b", 10);
            trpl::yield_now().await;
            slow("b", 15);
            trpl::yield_now().await;
            slow("b", 350);
            trpl::yield_now().await;
            println!("'b' finished.");
        };

        trpl::select(a, b).await;
    });
}
// 1.7 this is "cooperative multitasking":
//      1. each future decides WHEN it hands control back (await points)
//      2. so each future is also RESPONSIBLE for not blocking for too long
//      3. compare with OS threads: OS can interrupt a thread anytime (preemptive),
//         a runtime cant interrupt a future that doesnt await
//      4. in some rust embedded OSes this is the ONLY kind of multitasking
//
// 1.8 async can be useful even for compute-bound work: its a tool to structure how parts of
//     the program share time (but overhead of the async state machine grows)
//
// 1.9 yielding is cheap but NOT free. dont put await points on every line:
//     1. breaking up a compute task can make it SLOWER, sometimes blocking briefly is better.
//     2. always measure, just remember the dynamic when work that should be concurrent happens in serial
//     3. outside trpl crate, for really long blocking work "tokio" has spawn_blocking, it moves
//        the work to a separate thread so the async threads stay free

// 2. building our own async abstractions: timeout(using select+sleep)
// 2.1 in real code you mostly use async/await directly, and select / join! on the outermost level
//     to control how the top level futures run

async fn timeout<F: Future>(future_to_try: F, max_time: Duration) -> Result<F::Output, Duration> {
    match trpl::select(future_to_try, trpl::sleep(max_time)).await {
        Either::Left(output) => Ok(output),
        Either::Right(_) => Err(max_time),
    }
}

fn main() {
    yield_demo();

    trpl::block_on(async {
        let slow_fut = async {
            trpl::sleep(Duration::from_secs(5)).await;
            "Finally finished"
        };

        match timeout(slow_fut, Duration::from_secs(2)).await {
            Ok(message) => println!("Succeeded with '{message}'"),
            Err(duration) => println!("Failed after {} seconds", duration.as_secs()),
        }
    });
}

// 3. things to remember
//      1. no await point = nobody else runs. blocking calls (thread::sleep, heavy cpu, blocking io)
//         inside async blocks freeze every other future on that thread
//      2. yield_now().await = "let others run, then continue me"
//      3. select returns Either (Left/Right), first argument is polled first

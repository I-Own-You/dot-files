// traits for async: Future, Pin, Unpin, Stream
//
// this chapter is "what is under the hood", you rarely write this by hand.

use std::future::Future;
use std::pin::{Pin, pin};
use std::task::{Context, Poll};
use std::time::Duration;

// 1. Future trait (this is what every "async" block/function compiles to)
//
//      pub trait Future {
//          type Output;
//          fn poll(self: Pin<&mut Self>, cx: &mut Context<'_>) -> Poll<Self::Output>;
//      }
//
// 1.1 Output - what the future resolves to (same idea as Item in Iterator)
// 1.2 poll   - asks the future: "are you done?"
//
// 1.3 Poll is the answer:
//
//      enum Poll<T> { Ready(T), Pending }
//
//      Ready(T) - done, here is the value
//      Pending  - not yet, ask me again later
//
//      looks like Option but means something else: Pending is "check later", not "no value"
//
// 1.4 never poll again after Ready, most futures panic if you do
//
// 1.5 ".await" is compiled to a loop that calls poll, but it is NOT a busy loop:
//     on Pending the control goes back to the runtime, runtime runs other futures
//     and polls this one again later
// 1.6 how does the runtime know WHEN to poll again ? thats the "cx: Context", it holds a waker.
//     a future that returns Pending must make sure the waker is called when it can progress,
//     otherwise nobody will ever poll it again.
//     you only care about this when writing a Future by hand (like below code)
struct CountDown(u32);

impl Future for CountDown {
    type Output = &'static str;

    // "mut self" is ok here because CountDown is Unpin (u32 inside), "Unpin" is explained lower in the code
    fn poll(mut self: Pin<&mut Self>, cx: &mut Context<'_>) -> Poll<Self::Output> {
        if self.0 == 0 {
            Poll::Ready("liftoff")
        } else {
            println!("pending, {} left", self.0);
            self.0 -= 1;
            // "wake me up right away", without this the runtime would never poll us again
            cx.waker().wake_by_ref();
            Poll::Pending
        }
    }
}

// 2. Pin and Unpin
//
// 2.1 the problem:
//      1. async block -> state machine (an enum), one variant per section between awaits
//      2. locals that live across an await can reference each other
//      3. so the state machine can hold a reference to ITSELF (self-referential struct)
//      4. moving it (push into a Vec, return from a function) changes its address,
//         internal references still point to the OLD address -> dangling pointer
//
// 2.2 Pin<P>:
//      1. wrapper around a pointer-like type (&mut T, Box<T>, Rc<T>...)
//      2. guarantee: the value it points to will NOT move in memory
//      3. Pin<Box<T>> pins T, not the Box. the Box itself can still move freely
//      4. Pin has no behavior of its own (unlike Rc), its only a compile time restriction
//
// 2.3 that is why poll takes "self: Pin<&mut Self>": to poll a future it must be pinned
//
// 2.4 Unpin:
//      1. marker trait, same family as Send/Sync, has no methods
//      2. means: "this type is safe to move even if it is behind a Pin"
//      3. implemented automatically for almost everything (numbers, String, Vec...)
//      4. async blocks are the special case: !Unpin
//      5. it ONLY matters when the type is behind a pointer in Pin, e.g. Pin<&mut T>
//         if T: Unpin, Pin does not restrict you at all
//
// 2.5 ".await" pins the future for you, thats why you dont see Pin in everyday async code

// 3. when you actually meet Pin: collection of futures (join_all)
//
// 3.1 every async block has its own unique anonymous type, even with identical Output
//     so you cant mix them in a Vec, same as two different structs
//     -> use a trait object: dyn Future<Output = ()>
//
// 3.2 Vec<Box<dyn Future<Output = ()>>> + trpl::join_all does NOT compile:
//         error: "dyn Future<Output = ()>" cannot be unpinned
//     why: Box<T> implements Future only if T: Unpin, and async blocks are !Unpin
//
// 3.3 fix: pin the futures. two ways:
//      1. pin!(...)        - pinned on the stack, gives Pin<&mut dyn Future>
//                            use when futures live in the current scope
//      2. Box::pin(...)    - pinned on the heap, gives Pin<Box<dyn Future>>
//                            use when you need to return/store them beyond the scope

fn main() {
    trpl::block_on(async {
        // 1.7 awaiting our hand written future
        let msg = CountDown(3).await;
        println!("{msg}");

        // 3.3.1 pin! version
        let fut1 = pin!(async {
            trpl::sleep(Duration::from_millis(300)).await;
            println!("one");
        });
        let fut2 = pin!(async {
            trpl::sleep(Duration::from_millis(100)).await;
            println!("two");
        });
        let fut3 = pin!(async {
            trpl::sleep(Duration::from_millis(200)).await;
            println!("three");
        });

        let futures: Vec<Pin<&mut dyn Future<Output = ()>>> = vec![fut1, fut2, fut3];
        // unknown amount of futures at compile time, thats the difference from trpl::join!
        trpl::join_all(futures).await;

        // 3.3.2 Box::pin version
        let futures: Vec<Pin<Box<dyn Future<Output = ()>>>> = vec![
            Box::pin(async { println!("boxed 1") }),
            Box::pin(async { println!("boxed 2") }),
        ];
        trpl::join_all(futures).await;
    });
}

// common errors:
//
//  error / situation                                    | what to do
//  ----------------------------------------------------------------------------------
//  "cannot be unpinned" / "Unpin is not implemented"    | pin!(fut) or Box::pin(fut)
//  need Vec of different futures                        | Vec<Pin<Box<dyn Future<Output = T>>>>
//  fixed number of futures known at compile time        | trpl::join! (no Pin needed)
//  unknown number of futures                            | trpl::join_all + pinned futures
//  calling .next() on a stream complains about Unpin    | pin!(stream) first
//  writing your own Future                              | poll + remember to call the waker
//  normal async code                                    | forget all of this, .await does it

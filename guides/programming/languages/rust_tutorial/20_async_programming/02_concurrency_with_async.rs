// most of the times, threads differ from async/await but could be interchangabe as well!
// performance wise they differ as well

use std::{sync::mpsc, thread, time::Duration};

fn main() {
    // 1. we start by making our top level function async by wrapping it inside "block_on", usually
    //    its done all the time so that everyting could be async inside
    trpl::block_on(async {
        // 2. we include our loop inside a task, similar to thread::spawn
        trpl::spawn_task(async {
            for i in 1..10 {
                println!("hi number {i} from the first task!");
                // 3. async analogue for thread sleep
                trpl::sleep(Duration::from_millis(500)).await;
            }
        });
        // 5. the above for loop is inside a task, its shutdown once "main" function ends so it
        //    could not finish and be abandoned so you could return it into a variable as you did
        //    with threads and .join it later
        // let handle = ...

        // 4. the thread is released when this for loop finishes
        for i in 1..5 {
            println!("hi number {i} from the second task!");
            trpl::sleep(Duration::from_millis(500)).await;
        }

        // 6. here, you would join the task to wait for finish and only then abandoning the "main"
        //    function, but instead of .join, you use .await() since task itself handle a
        //    future, and also the return value of it is Result so we could also unwrap it
        // handle.await.unwrap();

        // 7. actually, we dont even need to spawn a task, we could just join futures into one
        //    single future and await it and do wahtever we want with the result using trpl::join
        let fut1 = async {
            for i in 1..10 {
                println!("hi number {i} from the first task!");
                trpl::sleep(Duration::from_millis(500)).await;
            }
        };
        let fut2 = async {
            for i in 1..5 {
                println!("hi number {i} from the second task!");
                trpl::sleep(Duration::from_millis(500)).await;
            }
        };
        // 7.1 we skip the data since we dont need it
        trpl::join(fut1, fut2).await;
        // 7.2 the above code especially with trpl::join is different from what OS would do, if a
        //   future is ready, ::join fairly uses it and doesnt allow other future to race against
        //   it(which means the order will be preserved),
        //   OS would allow to race it and for how long, this is a bonus of having a rutnime
        //   which decides what is task to check and for how long (actually its complicated, to make
        //   a fair runtime it requires a lot of complex logic and often a runtime uses OS threads
        //   under the hood, and many give options to either enable/disable the fairness of chosing tasks)

        // 8. what about sending/receiving data wihtut using threads ?
        // 8.1 trpl::channel() similar version of mpsc::channel() but with a difference
        let (sender, mut receiver) = trpl::channel();
        let val = String::from("hi");
        sender.send(val).unwrap();
        // 8.3 since .recv() produces a future we need to await isntead of producing a value, we
        //   need our receiver as mutable defined
        let received = receiver.recv().await.unwrap();
        println!("received '{received}'");
        // 8.4 the point of this example is that without async/await, you would block the OS thread
        //   when using .recv(), but with async/await you block the future only, give back control
        //   to the runtime which can go to other futures and pause/resume them and work on them

        // 9. in real world, you will await unknown amount of data, so you are better off with a loop
        let (sender, mut receiver) = trpl::channel();
        let vals = vec![
            String::from("hi"),
            String::from("from"),
            String::from("the"),
            String::from("future"),
        ];
        for val in vals {
            sender.send(val).unwrap();
            trpl::sleep(Duration::from_millis(500)).await;
        }
        // 9.1 for loop cannot handle async produced values yet, but "while let"(new syntax) can!
        //     1. this loop itself is a conditional one,
        //     2. its the loop version of "if let"
        //     3. it will continue to execute while the pattern matches
        while let Some(value) = receiver.recv().await {
            println!("received '{value}'");
        }
        // 9.2 there are some problems with this code:
        //      1. the messages arrive all at once after 2 seconds(instead of every 500ms)
        //      2. loop never ends
        //
        //      why ?:
        //              inside an "async block", the order of "await" keywords is also the order in which
        //              they are executed when the program runs
        //
        // 9.3 so to make it truly concurrent(which is not the case now) we would need send/receive
        //   in their own async blocks so they can work separately and not affect each others order
        // 9.3.1 seaprate async block for sender
        let sender_future = async move {
            // 9.3.5 we fix the while let loop not finishing by making the async block of sender "move"
            //       which basically drops data once the block is done
            let vals = vec![
                String::from("hi"),
                String::from("from"),
                String::from("the"),
                String::from("future"),
            ];
            for val in vals {
                sender.send(val).unwrap();
                trpl::sleep(Duration::from_millis(500)).await;
            }
        };
        // 9.3.2 seaprate async block for receiver
        let receiver_future = async {
            // 9.3.4 while let still doesnt finish the loop though because the way it interacts with trpl::join:
            //      1. ::join completes only once both futures completed
            //      2. sender_future completes once it finishes sleeping after sending last value from "vals"
            //      3. receiver_future compltes once the loop ends
            //      4. while let loop will not end until receiver gets None
            //      5. receiver will get None only when the other channel closes
            //      6. the channel closes only if we call receiver.close() or if the sender is dropped
            //      7. we dont close channel and the sender will drop only outside async block passed to "block_on"
            //
            //      trpl::join basically is blocked because of completing futures which starts from 1 step all over again
            //
            while let Some(value) = receiver.recv().await {
                println!("received '{value}'");
            }
        };
        // 9.3.3 join futures into one future and let them work separately
        trpl::join(sender_future, receiver_future).await;

        // 10. what about sending from multiple futures ?
        let (sender, mut receiver) = trpl::channel();
        // 10.1 trpl channels are also mspc ones, so you can have multiple of them
        let sender2 = sender.clone();
        let sender2_future = async move {
            let vals = vec![
                String::from("hi"),
                String::from("from"),
                String::from("the"),
                String::from("future"),
            ];
            for val in vals {
                sender2.send(val).unwrap();
                trpl::sleep(Duration::from_millis(500)).await;
            }
        };
        let receiver_future = async {
            while let Some(value) = receiver.recv().await {
                println!("received '{value}'");
            }
        };
        let sender_future = async move {
            let vals = vec![
                String::from("more"),
                String::from("messages"),
                String::from("for"),
                String::from("you"),
            ];
            for val in vals {
                sender.send(val).unwrap();
                trpl::sleep(Duration::from_millis(1500)).await;
            }
        };
        // 10.2 instead of trpl::join we use trpl::join! macro which awaits any amount of futures
        //      that are known at compile time(there is a way to await unknown amount at compile time,
        //                                     which woill be discussed later)
        trpl::join!(sender2_future, sender_future, receiver_future);
    });

    // the brilliant part about the code above is that we didnt created any OS thread for this as we
    // would create with thread::spawn
}

// there is a thing called STREAM, its basically futures one after the other, as an exmple our 
// while loop which receives data thorugh receiver.recv()

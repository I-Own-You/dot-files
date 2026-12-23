// streams: futures in sequence
//
// short chapter, no new language mechanism. its all about one idea (async iteration) and one
// common mistake (StreamExt must be in scope).

// 1 stream - sequence of items that become available OVER TIME (basicaly an async iterator)
// 1.1 one Future gives ONE value, one Stream gives MANY values
// 1.2 Stream = Iterator + Future (both traits)
// 1.3 receiver.recv().await in a "while let" loop is exactly "give me the next item, when ready"
//
// 1.4 real life examples of streams:
//      1. items arriving in a queue
//      2. chunks of a big file read incrementally (file doesnt fit into memory)
//      3. data arriving over the network over time
//
// 1.5 why bother: streams are futures-like, so you can combine them with other async things:
//      1. batch events so you dont trigger too many network calls
//      2. put timeouts on long running sequences
//      3. throttle UI events to avoid useless work

// 2. iterators vs streams
//
//                          Iterator                     Stream
//  _________________________________________________________________________________
//  time                    synchronous                  asynchronous
//  getting an item         iter.next()                  stream.next().await
//  end of items            None                         None
//  utility methods         map, filter, .etc            same ones, from StreamExt
//
// 2.1 only 2 differences: time (sync vs async) and the API (next() vs next().await)
//     they are similar because a STREAM is basically an async iterator
// 2.2 trpl::Receiver is just a specific stream (waits for messages),
//     the general stream API is broader: "next item, asynchronously"

// 3. any iterator can become a stream
// 3.1 trpl::stream_from_iter(iter) wraps a sync iterator into a stream
// 3.2 then you consume it with "while let Some(x) = stream.next().await"

// 4. Stream vs StreamExt
//
// 4.1 if you forget the import you get:
//         error[E0599]: no method named "next" found for struct ...
//         because: items from traits can only be used if the trait is in scope
//
//         and the compiler suggests a bunch of traits (Iterator, Searcher...), ignore those,
//         you need the StreamExt one
//
// 4.2 why StreamExt and not Stream (you would expect Stream to have next):
//      1. Stream    - low level interface, the bare minimum (Iterator + Future combined)
//      2. StreamExt - higher level API on top of Stream: next() and all the utility methods similar to Iterator ones
//      3. "Ext" = extension trait, common rust community pattern to extend one trait with another
//
// 4.3 neither Stream nor StreamExt is in std yet, but most crates use similar definitions
//     (they come from the "futures" crate, trpl re-exports them)
//
// 4.4 so the fix is one line:  use trpl::StreamExt;
//     and once its in scope you get ALL the utility methods, not only next()

use trpl::StreamExt;

fn main() {
    // 5. iterator -> stream -> consume
    trpl::block_on(async {
        let values = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10];
        // 5.1 normal sync iterator, doubles every value
        let iter = values.iter().map(|n| n * 2);
        // 5.2 sync iterator -> stream
        let mut stream = trpl::stream_from_iter(iter);
        // 5.3 "mut" is needed because next() takes &mut self (same as with iterators)
        while let Some(value) = stream.next().await {
            println!("The value was: {value}");
        }
    });
}

// 6. things to remember
//      1. no mechanism in the language, a stream is just a trait for "async iterator"
//      2. no "next found" error -> use trpl::StreamExt
//      3. .next() has the bound "where Self: Unpin", for streams that are !Unpin
//         you need pin! first (discussed later)

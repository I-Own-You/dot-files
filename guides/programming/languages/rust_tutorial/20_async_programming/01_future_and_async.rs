// 1. key elements in async programming in rust are:
//      1. future
//      2. async/await

// 2. future - value that may not be ready now but will be ready  at some point in the future.
//
//      1. Rust provides a "Future" trait so that different async operations can be implemented with
//         different data structures but common interface.
//      2. In rust, "futures" are types tha implemente "Future" trait.
//      3. each "future" holds its own information about the progress that has been made and that it
//         is "ready"
//      4. futures in rust are lazy, they dont do anything on their own, you need to ask them to do
//         something by awaiting it with "await"

// 3. "async" can be applied to blocks and functions to specify that they can be: interrupted/resumed
// 3.1 within an "async" block/function you can use "await" to await a "future"(to wait until its ready)
// 3.2 any point where you "await" a future within an "async" block/function is a potential spot for
//     that block/function to pause or resume.
// 3.3 the process of checking with a "future" to see if its value is ready is called: "polling"

// for this chapter you will need "trpl" crate, it wraps "features" and "tokio" crates which we will use,
// "features" is the oficial crate from rust where all experimental stuff with features happens
//       in cmd: cargo add trpl

// crates.io has a lot of crates wich provides async runtimes and functionality

use trpl::{Either, Html};

fn main() {
    let args: Vec<String> = std::env::args().collect();
    let url = &args[1];
    // 1. to use "await" inside a function, the function msut be "async"
    // 2. "main" function cant be async since rust needs a runtime(Rust crate that manages the
    //                                                             details of executing async code)
    // 3. "main" can initialize a runtime, but not be a runtime itself (every rust program has a
    //    place where the runtime is set and executes the futures)
    // match page_title(url).await {
    //     Some(title) => println!("The title for {url} was {title}"),
    //     None => println!("{url} had no title"),
    // }
    //
    // 4. "trpl" crate has "block_on" function which takes a future as an argument and blocks the
    //    current thread until the future is completed and returns the value future produced
    //    ( behind the scene, "block_on" sets up a rutnime using the "tokio" crate )
    // 5. we could pass the page_title2 function since it returns a feature but in real world you
    //    will rarely do only 1 async task, so usually you will pas a big async block to it:
    trpl::block_on(async {
        match page_title(url).await {
            Some(title) => println!("The title for {url} was {title}"),
            None => println!("{url} had no title"),
        }
    });
    // actually, everytime you see "await" inside an async funciton/block, control is given back to runtime.
    //
    // for this to work, rust needs to keep track of the state involved in the "async block" so that
    // the runtime could start some other work and then come back to some other work previously
    // paused one and continuing it rust needs a state machine
    //
    // writing the state machine manually would be a disaster, rust does it automatically
    //
    // "runtime" is the one executing that state machine.
    //
    // "executor" which is jsut a part of the runtime responsible for executing the async code
    //
    // "reactor" part of runtime that talks to the OS to learn "this socket has data now"(example)
    // so the "executor" know it needs to wake up a future
    //
    // some runtimes provide macros so that you can make "main" async, but they do the same as we
    // did with page_title2 function

    // 1. now lets make 2 concurrent calls and see which is faster
    trpl::block_on(async {
        // 1. we make a call for both urls and return for each a future with its internals, nothing
        //    really happened, remember, calling an async function doesnt mean executing it, since
        //    compiler makes it "sync" WITH "async body" inside it, so you need that body actaully
        //    being polled for readdines so "await" it by a runtime
        let title_fut_1 = final_page_title(&args[1]);
        let title_fut_2 = final_page_title(&args[2]);

        let (url, maybe_title) =
            // 2. trpl::select is the function taking our 2 futures which returns a value that
            //    indicates which future finished faster
            // 2.1. trpl::select function under the hood is built on top of "select" function from
            //      "futures" crate which is more capable that trpl one and also more complex. 
            match trpl::select(title_fut_1, title_fut_2).await {
                // 3. since both of them can finish anyway, we dont get back a Result<T,E> but
                //    instead we get back a type called trpl::Either which is similar to Result but
                //    it has no success/error.
                //
                //    Either has 2 cases, Left/Right which means either one or the other, roughly
                //    looking like this:
                //                             enum Either<A, B> {
                //                                 Left(A),
                //                                 Right(B),
                //                             }
                //
                // 3.1 Left will return the firt argumen to trpl::select and Right the second one
                Either::Left(left) => left,
                Either::Right(right) => right,
            };

        println!("{url} returned first");
        match maybe_title {
            Some(title) => println!("Its page title was: '{title}'"),
            None => println!("It had no title."),
        }
    })
}

// cli: cargo run -- "https://www.rust-lang.org"
// 1. we mark the function "async" in fron of "fn" keyword
// 2. we take a page as url parameter
async fn page_title(url: &str) -> Option<String> {
    // 2. we make a request to that page by "awaiting" it (here function blocks)
    // 2.1 actually here we await the first bytes of response from the server, not the full body
    let response = trpl::get(url).await;
    // 3. we get the response from the request by "awaiting" it (here function blocks again)
    // 3.1 here is where we actually wait for the full response body from the server
    let response_text = response.text().await;
    // 3.2 because .await is put after the expression you are awaiting, its easy to chain
    //   operations like below
    // let response_text = trpl::get(url).await.text().await;
    // 4. we parse the response text to take the content of <title> element
    Html::parse(&response_text)
        .select_first("title")
        .map(|title| title.inner_html())
}
// 1. when rust sees a:
//        1. block marked with "async", it compiles it into a unique anonymous data
//           type that implements Future trait.
//
//        2. functiion marked with "async", it compiled it into a non-async function whose body is an
//           async block.
//           note: the return type of such a function is the type of the anonymous data type the
//                 compiler creates for that "async" block
//
// 2. "async fn" is equivalent to writing a function that returns a "future" of the return type.
//    for the coompiler, the above function would look like this:
fn page_title2(url: &str) -> impl Future<Output = Option<String>> {
    // "async move" is because of "url" parameter being used in the block, since futures are lazy,
    // we return a function that is not yet executed which means without "move" the local "url"
    // would live too short(it goues out of scope when function exits) but we need it as a reference
    // for our future, so we move it for later use
    async move {
        let text = trpl::get(url).await.text().await;
        Html::parse(&text)
            .select_first("title")
            .map(|title| title.inner_html())
    }
}

// cli: cargo run -- "https://www.rust-lang.org" "https://www.rust-lang.org"
async fn final_page_title(url: &str) -> (&str, Option<String>) {
    let response_text = trpl::get(url).await.text().await;
    let title = Html::parse(&response_text)
        .select_first("title")
        .map(|title| title.inner_html());
    (url, title)
}

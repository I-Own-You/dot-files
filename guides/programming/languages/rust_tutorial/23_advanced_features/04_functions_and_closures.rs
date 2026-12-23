// 1. fn (lowercase) is a type: function pointer
//    Fn, FnMut, FnOnce are traits: closures
//
// 1.1 fn implements all 3 traits, so prefer generics with Fn traits: they accept both
// 1.2 use "fn" only if closures are not possible, for example with C code
fn add_one(x: i32) -> i32 {
    x + 1
}

fn do_twice(f: fn(i32) -> i32, arg: i32) -> i32 {
    f(arg) + f(arg)
}

#[derive(Debug)]
#[allow(dead_code)]
enum Status {
    Value(u32),
    Stop,
}

// 2. return a closure with "impl Trait": only one concrete type
fn adder() -> impl Fn(i32) -> i32 {
    |x| x + 1
}

// 3. every closure has its own type, to mix them use a trait object
fn boxed_adder() -> Box<dyn Fn(i32) -> i32> {
    Box::new(|x| x + 1)
}
fn boxed_adder_with(init: i32) -> Box<dyn Fn(i32) -> i32> {
    Box::new(move |x| x + init)
}

fn main() {
    println!("{}", do_twice(add_one, 5)); // 12
    println!("{}", adder()(1));

    // 4. a function name can be used where a closure is expected
    let strings: Vec<String> = [1, 2, 3].iter().map(ToString::to_string).collect();
    println!("{strings:?}");

    // 4.1 enum variants with data are functions too
    let statuses: Vec<Status> = (0..3).map(Status::Value).collect();
    println!("{statuses:?}");

    let handlers = vec![boxed_adder(), boxed_adder_with(123)];
    for handler in handlers {
        println!("{}", handler(5));
    }
}

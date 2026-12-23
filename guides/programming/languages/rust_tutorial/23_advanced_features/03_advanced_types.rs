use std::collections::HashMap;

// 1. newtype: a NEW type, compiler wont let you mix it up
struct Meters(u32);

fn walk(distance: Meters) {
    println!("{} m", distance.0);
}

// 1.1 it also hides internals: users dont know there are ids and a HashMap
#[derive(Default)]
struct People(HashMap<i32, String>);

impl People {
    fn add(&mut self, name: &str) {
        let id = self.0.len() as i32;
        self.0.insert(id, name.to_string());
    }
}

// 2. type alias: just another NAME for the same type, no extra safety
type Kilometers = i32;

// 2.1 main use: shorten long types
type Thunk = Box<dyn Fn() + Send + 'static>;
// 2.2 std::io does: type Result<T> = std::result::Result<T, std::io::Error>;

fn make_thunk() -> Thunk {
    Box::new(|| println!("hi"))
}

// 3. "!" never type: the function never returns (diverging function)
fn fail() -> ! {
    panic!("never returns");
}

// 4. DST (dynamically sized type): size known only at runtime: str, [T], dyn Trait
//
// 4.1 always use them behind a pointer: &str, Box<str>, Rc<dyn Trait>
// 4.2 &str is 2 values: address + length
//
// 5. every generic has a hidden "T: Sized" bound, "?Sized" removes it
fn show<T: std::fmt::Display + ?Sized>(t: &T) {
    println!("{t}");
}

fn main() {
    walk(Meters(5));
    // walk(5); // error: expected Meters

    let mut people = People::default();
    people.add("Ann");

    let x: i32 = 5;
    let y: Kilometers = 5;
    println!("{}", x + y);

    make_thunk()();

    // 3.1 "!" can become any type, thats why this works:
    for text in ["3", "abc"] {
        let n: u32 = match text.parse() {
            Ok(n) => n,
            Err(_) => continue, // continue is "!", so are panic! and endless loop
        };
        println!("{n}");
    }
    if people.0.is_empty() {
        fail();
    }

    show("a str without a fixed size"); // T = str
}

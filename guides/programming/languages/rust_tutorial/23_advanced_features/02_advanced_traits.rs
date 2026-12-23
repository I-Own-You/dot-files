use std::fmt;
use std::ops::Add;

// 1. associated type - a type placeholder inside a trait
//
// 1.1 compared to generics: with "trait Iterator<T>" you could implement it many times
//                           for one type and would have to say which one you want,
//                           with "type Item" there is only ONE impl per type
struct Counter {
    count: u32,
}

impl Iterator for Counter {
    type Item = u32;

    fn next(&mut self) -> Option<Self::Item> {
        if self.count < 5 {
            self.count += 1;
            Some(self.count)
        } else {
            None
        }
    }
}

// 2. operator overloading: only operators from std::ops, you cant invent new ones
//
// 2.1 the definition is: trait Add<Rhs = Self>
//                        "Rhs = Self" is a default type parameter
// 2.2 defaults are used to: extend a trait without breaking old code,
//                           or allow customization that most users dont need
#[derive(Debug, Clone, Copy, PartialEq)]
struct Point {
    x: i32,
    y: i32,
}

impl Add for Point {
    type Output = Point;
    fn add(self, other: Point) -> Point {
        Point { x: self.x + other.x, y: self.y + other.y }
    }
}

struct Millimeters(u32);
struct Meters(u32);

// 2.3 here we replace the default Rhs
impl Add<Meters> for Millimeters {
    type Output = Millimeters;
    fn add(self, other: Meters) -> Millimeters {
        Millimeters(self.0 + other.0 * 1000)
    }
}

// 3. same method names
trait Pilot {
    fn fly(&self);
    fn name() -> &'static str;
}
trait Wizard {
    fn fly(&self);
}
struct Human;

impl Human {
    fn fly(&self) {
        println!("waving arms");
    }
    fn name() -> &'static str {
        "human"
    }
}
impl Pilot for Human {
    fn fly(&self) {
        println!("captain speaking");
    }
    fn name() -> &'static str {
        "pilot"
    }
}
impl Wizard for Human {
    fn fly(&self) {
        println!("up!");
    }
}

// 4. supertrait: to implement OutlinePrint the type MUST implement Display
trait OutlinePrint: fmt::Display {
    fn outline_print(&self) {
        let out = self.to_string(); // available thanks to Display
        let line = "*".repeat(out.len() + 4);
        println!("{line}\n* {out} *\n{line}");
    }
}

impl fmt::Display for Point {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        write!(f, "({}, {})", self.x, self.y)
    }
}
impl OutlinePrint for Point {}

// 5. newtype - gets around the orphan rule (Display and Vec are both not ours)
//
// 5.1 no runtime cost
// 5.2 Wrapper doesnt have Vec methods: implement the ones you want,
//     or implement Deref to get all of them
struct Wrapper(Vec<String>);

impl fmt::Display for Wrapper {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        write!(f, "[{}]", self.0.join(", "))
    }
}

fn main() {
    println!("{}", Counter { count: 0 }.sum::<u32>()); // 15

    let p = Point { x: 1, y: 0 } + Point { x: 2, y: 3 };
    assert_eq!(p, Point { x: 3, y: 3 });
    println!("{}", (Millimeters(5) + Meters(1)).0); // 1005

    let h = Human;
    h.fly();          // the method on the type itself wins
    Pilot::fly(&h);   // choose the trait
    Wizard::fly(&h);

    println!("{}", Human::name());            // human
    println!("{}", <Human as Pilot>::name()); // fully qualified syntax: no self to guess from
    // Pilot::name(); // error: which implementation ?

    p.outline_print();
    println!("{}", Wrapper(vec!["a".into(), "b".into(), ' '.into()]));
}

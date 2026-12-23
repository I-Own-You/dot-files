use std::marker::PhantomData;
use std::ops::Add;

// 1. phantom type parameter: exists only at compile time, takes no space
#[derive(Debug, Clone, Copy)]
struct Inch;
#[derive(Debug, Clone, Copy)]
struct Mm;

#[derive(Debug, Clone, Copy)]
struct Length<Unit>(f64, PhantomData<Unit>);

impl<U> Add for Length<U> {
    type Output = Length<U>;
    fn add(self, o: Self) -> Self {
        Length(self.0 + o.0, PhantomData)
    }
}

// 2. empty trait as a marker bound
trait Printable {}
impl Printable for Inch {}
fn only_marked<T: Printable + std::fmt::Debug>(t: T) {
    println!("{t:?}");
}

// 3. lifetime bounds: T: 'a means all references inside T live at least 'a
struct Holder<'a, T: 'a>(&'a T);

// 4. 'a: 'b means 'a lives at least as long as 'b, so it can be shortened (coercion)
fn first<'a: 'b, 'b>(a: &'a i32, _b: &'b i32) -> &'b i32 {
    a
}

fn main() {
    let a: Length<Inch> = Length(1.0, PhantomData);
    let _m: Length<Mm> = Length(1.0, PhantomData);
    println!("{}", (a + a).0);
    // a + _m; // error: different units

    only_marked(Inch);
    let n = 5;
    println!("{}", Holder(&n).0);
    println!("{}", first(&n, &n));
}

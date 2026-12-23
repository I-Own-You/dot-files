// 1. pick the weakest requirement you can
//      Fn      reads captures, call many times
//      FnMut   changes captures, call many times
//      FnOnce  may consume captures, call once (every closure is at least this)
fn call_mut(mut f: impl FnMut()) {
    f();
    f();
}
fn call_once(f: impl FnOnce() -> String) -> String {
    f()
}

// 2. returning closures needs "move", otherwise they borrow dead locals
fn counter() -> impl FnMut() -> u32 {
    let mut n = 0;
    move || {
        n += 1;
        n
    }
}

// 3. diverging function, "!" type (never type, its quite new)
fn die() -> ! {
    panic!("bye")
}

fn main() {
    let mut count = 0;
    call_mut(|| count += 1);
    println!("{count}");

    let s = String::from("moved out");
    println!("{}", call_once(move || s));

    let mut c = counter();
    println!("{} {}", c(), c());

    // 4. std methods taking closures
    let v = [1, 2, 3, 4];
    println!("{}", v.iter().any(|&x| x == 2));
    println!("{}", v.iter().all(|&x| x > 0));
    println!("{:?}", v.iter().find(|&&x| x > 2));         // the element
    println!("{:?}", v.iter().position(|&x| x > 2));      // its index
    println!("{}", v.iter().fold(0, |acc, x| acc + x));

    // 5. higher order functions: chain instead of a loop
    let sum: u32 = (0..)
        .map(|n| n * n)
        .take_while(|&sq| sq < 100)
        .filter(|sq| sq % 2 == 1)
        .sum();
    println!("{sum}");

    if v.is_empty() {
        die();
    }
}

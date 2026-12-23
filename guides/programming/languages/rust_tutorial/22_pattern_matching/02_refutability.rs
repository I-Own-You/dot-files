fn main() {
    let value: Option<i32> = Some(1);

    // 1. let needs an irrefutable pattern, what would happen with None ?
    //
    // let Some(x) = value; // error[E0005]: refutable pattern in local binding

    // 2. fix: let ... else
    // 2.1 the else block MUST leave: return, break, continue, panic!
    // 2.2 unlike if let, "x" is available after this line
    let Some(x) = value else {
        return;
    };
    println!("{x}");

    // 3. the opposite: irrefutable pattern where failure is expected,
    //    compiles, but with a warning since else is never reached
    //
    // let y = 5 else { return; };

    // 4. match with a single irrefutable arm is allowed, but just use let
}

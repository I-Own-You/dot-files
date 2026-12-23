// 1. combinators work on the value without writing a match
fn main() {
    let some: Option<i32> = Some(2);
    let none: Option<i32> = None;

    println!("{:?}", some.map(|x| x * 10));                    // change the value inside
    println!("{:?}", some.and_then(|x| (x > 5).then_some(x))); // closure returns Option
    println!("{:?}", none.or(some));                           // eager default
    println!("{:?}", none.or_else(|| Some(9)));                // lazy default
    let mut slot = None;
    println!("{}", slot.get_or_insert_with(|| 7));             // fill if empty

    // 2. same for Result, map_err changes only the error
    let r: Result<i32, String> = "5".parse::<i32>().map_err(|e| e.to_string());
    println!("{:?}", r.map(|n| n * 2));

    // 3. iterating over Results
    let input = ["1", "x", "3"];
    let ok: Vec<i32> = input.iter().filter_map(|s| s.parse().ok()).collect(); // skip bad
    let all: Result<Vec<i32>, _> = input.iter().map(|s| s.parse::<i32>()).collect(); // fail on first
    let (good, bad): (Vec<_>, Vec<_>) =
        input.iter().map(|s| s.parse::<i32>()).partition(Result::is_ok); // keep both
    println!("{ok:?} {all:?}\n{good:?} {bad:?}");
}

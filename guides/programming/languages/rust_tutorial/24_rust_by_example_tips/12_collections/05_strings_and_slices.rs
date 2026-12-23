fn main() {
    // 1. escapes
    println!("\x52 \u{211D} \" \\");
    println!("a line that \
              continues without the line break and indentation");

    // 2. raw strings: no escapes, add # if you need quotes inside
    println!(r"\x52 stays as is");
    println!(r#"say "hi""#);

    // 3. byte strings are &[u8; N], not &str, don't have to be UTF-8
    let bytes = b"rust";
    println!("{bytes:?} {:?}", std::str::from_utf8(bytes)); // can fail

    // 4. useful methods
    let s = "the quick fox, ,";
    for word in s.split_whitespace().rev() {
        println!("{word}");
    }
    println!("{}", s.trim_matches(&[' ', ','][..]));
    println!("{}", s.replace("fox", "dog"));
    println!("{}", "7".chars().next().and_then(|c| c.to_digit(10)).unwrap_or(0));
    println!("{}", s.to_owned().len());

    // 5. slices: .get() returns Option instead of panic
    let xs = [1, 2, 3];
    println!("{:?} {:?}", xs.get(1), xs.get(10));
    let v: Vec<i32> = Vec::with_capacity(10); // allocate once
    println!("{} {}", v.len(), v.capacity());

    // 6. zip pairs two iterators, flatten removes one level
    for (a, b) in xs.iter().zip(["a", "b", "c"]) {
        println!("{a}{b}");
    }
    println!("{:?}", Some(Some(1)).flatten());
    println!("{:?}", vec![vec![1], vec![2]].into_iter().flatten().collect::<Vec<_>>());

    // 7. map_while stops at the first None
    let n: Vec<i32> = ["1", "2", "x", "4"].iter().map_while(|s| s.parse().ok()).collect();
    println!("{n:?}"); // [1, 2]
}

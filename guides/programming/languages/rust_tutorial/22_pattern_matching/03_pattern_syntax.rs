struct Point {
    x: i32,
    y: i32,
    z: i32,
}

enum Color {
    Rgb(i32, i32, i32),
    Hsv(i32, i32, i32),
}

enum Message {
    Quit,
    Move { x: i32, y: i32 },
    Write(String),
    ChangeColor(Color),
}

fn literals_or_ranges() {
    let x = 5;
    // 1. arms are checked from top to bottom, the exact match wins
    match x {
        1 => println!("literal"),
        2 | 3 => println!("2 or 3"),        // "|" means or
        4..=10 => println!("from 4 to 10"), // "..=" includes the end
        _ => println!("anything else"),
    }

    // 2. ranges work only with numbers and char, empty range is a compile error
    match 'c' {
        'a'..='j' => println!("early letter"),
        'k'..='z' => println!("late letter"),
        _ => println!("something else"),
    }
}

fn shadowing() {
    let x = Some(5);
    let y = 10;
    // 1. a name inside a pattern is a NEW variable, it does not compare
    match x {
        Some(50) => println!("got 50"),
        Some(y) => println!("matched, y = {y}"), // 5, not 10
        _ => println!("default"),
    }
    // 2. to compare with the outer "y" use a match guard (see guards())
    println!("x = {x:?}, y = {y}"); // Some(5), 10
}

fn destructuring() {
    // 1. structs
    let p = Point { x: 0, y: 7, z: 0 };
    let Point { x: a, y: b, z: _ } = p; // new names
    let Point { x, y, z } = p; // shorthand, same names as fields
    println!("{a} {b} {x} {y} {z}");

    // 1.1 mix literals (test) and variables (bind)
    match p {
        Point { x, y: 0, .. } => println!("on x axis at {x}"),
        Point { x: 0, y, .. } => println!("on y axis at {y}"), // this one
        Point { x, y, .. } => println!("on neither: ({x}, {y})"),
    }

    // 2. enums: the pattern has the same form as the variant definition
    // 3. nesting works at any depth
    let messages = [
        Message::Quit,
        Message::Move { x: 1, y: 2 },
        Message::Write(String::from("hi")),
        Message::ChangeColor(Color::Rgb(0, 160, 255)),
        Message::ChangeColor(Color::Hsv(0, 160, 255)),
    ];
    for msg in messages {
        match msg {
            Message::Quit => println!("quit"),
            Message::Move { x, y } => println!("move {x} {y}"),
            Message::Write(text) => println!("text: {text}"),
            Message::ChangeColor(Color::Rgb(r, g, b)) => println!("rgb {r} {g} {b}"),
            Message::ChangeColor(Color::Hsv(h, s, v)) => println!("hsv {h} {s} {v}"),
        }
    }

    // 4. structs inside tuples and so on
    let ((feet, inches), Point { x, y, .. }) = ((3, 10), Point { x: 3, y: -10, z: 0 });
    println!("{feet} {inches} {x} {y}");

    // 5. arrays
    let [first, .., last] = [1, 2, 3, 4];
    println!("{first} {last}");
}

// 1. "_" ignores the whole parameter, useful when a trait forces the signature
fn only_second(_: i32, y: i32) {
    println!("{y}");
}

fn ignoring() {
    only_second(3, 4);

    // 2. nested "_": check the shape, dont care about the value inside
    let mut setting = Some(5);
    let new_setting = Some(10);
    match (setting, new_setting) {
        (Some(_), Some(_)) => println!("cant overwrite"),
        _ => setting = new_setting,
    }
    println!("{setting:?}"); // Some(5)

    let numbers = (2, 4, 8, 16, 32);
    let (first, _, third, _, fifth) = numbers;
    println!("{first} {third} {fifth}");

    // 3. "_name" silences the unused variable warning, but it STILL BINDS
    let _unused = 5;
    let s = Some(String::from("hello"));
    if let Some(_) = s {
        println!("found"); // "_" doesnt bind, nothing is moved
    }
    println!("{s:?}");
    // if let Some(_s) = s {}  // would move the String into _s
    // println!("{s:?}");      // error: borrow of moved value

    // 4. ".." ignores all the remaining parts
    let origin = Point { x: 0, y: 0, z: 0 };
    let Point { x, .. } = origin;
    println!("{x}");

    let (first, .., last) = numbers;
    println!("{first} {last}");
    // let (.., second, ..) = numbers; // error: ".." only once, its ambiguous
}

fn guards() {
    // 1. match guard - extra "if" after the pattern, both must be true
    // 1.1 if let can also have a guard but its without "if" keyword as we saw above "&& age > 30"
    // 1.2 if let can also be used as a guard for "match"
    match Some(4) {
        Some(n) if n % 2 == 0 => println!("{n} is even"),
        Some(n) if let Some(new_n) = Some(n * 4) => println!("we multiplied 4, {}", new_n),
        Some(n) => println!("{n} is odd"),
        None => (),
    }

    // 2. comparing with an outer variable (fixes the shadowing problem)
    let y = 10;
    match Some(5) {
        Some(n) if n == y => println!("equal to y: {n}"),
        _ => println!("not equal"),
    }

    // 3. with "|" the guard applies to ALL of them: (4 | 5 | 6) if flag
    let flag = false;
    match 4 {
        // pattern first (any of 4, 5, 6), THEN the guard, you cant have 4 | 5 | (6 if flag) since
        // guard match is not part of the pattern itself, it belongs to the whole branch syntax
        4 | 5 | 6 if flag => println!("yes"),
        _ => println!("no"), // this one
    }
}

fn at_bindings() {
    // 1. "@" - test a value and save it in a variable at the same time
    let id = 5;
    match id {
        n @ 3..=7 => println!("in range: {n}"),
        10..=12 => println!("in another range, but we dont know which number"),
        n => println!("other: {n}"),
    }
    // 1.1 inside a struct it looks like: Hello { id: n @ 3..=7 }
}

fn main() {
    literals_or_ranges();
    shadowing();
    destructuring();
    ignoring();
    guards();
    at_bindings();
}

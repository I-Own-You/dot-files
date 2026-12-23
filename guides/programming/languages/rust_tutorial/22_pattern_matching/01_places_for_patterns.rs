fn main() {
    // 1. match: must be exhaustive, every possible value has to be covered
    let x: Option<i32> = Some(1);
    let _plus_one = match x {
        None => None,
        Some(i) => Some(i + 1),
    };

    // 2. let PATTERN = EXPRESSION;  even "let x = 5" is a pattern
    let (a, b, c) = (1, 2, 3);
    println!("{a} {b} {c}");
    // let (a, b) = (1, 2, 3); // error: the shapes dont match

    // 3. if let / else if / else if let: conditions can be unrelated to each other
    //    - compiler does NOT check that you covered everything
    let favorite_color: Option<&str> = None;
    let is_tuesday = false;
    let age: Result<u8, _> = "34".parse::<u8>();

    if let Some(color) = favorite_color {
        println!("color: {color}");
    } else if is_tuesday {
        println!("green");
    } else if let Ok(age) = age && age > 30 {
        // 3.1 new "age" shadows the old one, it exists only inside { }
        println!("purple");
        // 3.2 rust says let chains are not allowed, but they are allowed since 2024 as i checked,
        //     let chains means the above "&& age > 30" part, you can use "age" right away since its
        //     in scope already, before 2024 it was not possible
        //
        // 3.3 before 2024 you would do this instead
        //
        // if age > 30 {
        //     println!("purple");
        // } else {
        //     println!("orange");
        // }
    } else {
        println!("blue");
    }

    // 4. while let: loops as long as the pattern matches
    let (sender, receiver) = std::sync::mpsc::channel();
    std::thread::spawn(move || {
        for val in [1, 2, 3] {
            sender.send(val).unwrap();
        }
    });
    // recv() gives Err when the sender is dropped, so the loop stops
    while let Ok(value) = receiver.recv() {
        println!("{value}");
    }

    // 5. for: the thing right after "for" is a pattern
    for (index, value) in ['a', 'b', 'c'].iter().enumerate() {
        println!("{value} is at index {index}");
    }

    // 6. function parameters are patterns too
    let point = (3, 5);
    print_coordinates(&point);

    // 6.1 same for closure parameters
    let sum = |(x, y): (i32, i32)| x + y;
    println!("{}", sum(point));
}

fn print_coordinates(&(x, y): &(i32, i32)) {
    println!("({x}, {y})");
}

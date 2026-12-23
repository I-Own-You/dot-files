#[allow(dead_code)]
enum Status {
    Rich,
    Poor,
}

// 2. C-like enum: has numbers and can be cast with "as"
enum Number {
    Zero, // 0
    One,  // 1
}
enum Color {
    Red = 0xff0000,
    Green = 0x00ff00,
}

fn main() {
    // 1. "use" brings variants into scope
    use Status::{Poor, Rich};
    match Rich {
        Rich => println!("rich"),
        Poor => println!("poor"),
    }
    println!("{} {}", Number::Zero as i32, Number::One as i32);
    println!("#{:06x} #{:06x}", Color::Red as i32, Color::Green as i32);
}

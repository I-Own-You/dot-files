// 1. no implicit conversion between primitives, use "as"
type NanoSecond = u64; // alias: only a new name, no extra type safety

fn main() {
    let f = 65.4321_f32; // literal with type suffix
    let i = f as u8;     // 65, the fraction is cut off
    println!("{i} {}", i as char); // only u8 can be cast to char

    // 2. int to smaller int keeps the low bits
    println!("{}", 1000_i32 as u8); // 232
    println!("{}", -1_i32 as u8);   // 255
    // 3. float to int saturates
    println!("{} {}", 300.0_f32 as u8, -5.0_f32 as u8); // 255 0

    // 4. checked conversion instead of silent cutting
    println!("{:?}", u8::try_from(1000_i32)); // Err

    let t: NanoSecond = 5;
    println!("{t}");

    // 5. inference looks at later usage too
    let elem = 5u8;
    let mut v = Vec::new();
    v.push(elem); // now its Vec<u8>
    println!("{v:?}");
}

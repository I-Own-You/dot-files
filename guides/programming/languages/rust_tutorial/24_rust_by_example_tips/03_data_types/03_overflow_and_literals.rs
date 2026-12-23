use std::mem;

fn main() {
    // 1. literals
    println!("{} {} {} {}", 1_000_000, 0xff, 0o77, 0b1010);
    println!("{} {} {}", 1e3, 7.6e-2, b'A'); // 1e3 is f64, b'A' is u8

    // 2. bit operators
    println!("{} {} {} {} {}", 0b0011 & 0b0101, 0b0011 | 0b0101, 0b0011 ^ 0b0101, 1 << 5, 0x80u32 >> 2);

    // 3. overflow panics in debug and wraps in release, so say what you want
    println!("{:?}", 200u8.checked_add(100));     // None
    println!("{}", 200u8.wrapping_add(100));      // 44
    println!("{}", 200u8.saturating_add(100));    // 255
    println!("{:?}", 200u8.overflowing_add(100)); // (44, true)

    // 4. casts: same bits, new meaning
    println!("{} {}", 128u8 as i8, 232u8 as i8); // -128 -24
    println!("{}", f32::NAN as u8);              // 0
    // SAFETY: the value fits into u8, otherwise its undefined behaviour
    println!("{}", unsafe { 65.4f32.to_int_unchecked::<u8>() });

    // 5. size in bytes
    let xs = [0i32; 5];
    println!("{} {}", mem::size_of_val(&xs), mem::size_of::<char>()); // 20 4

    println!("{} {}", 2.0f64.powf(0.5), 2u32.pow(10));
}

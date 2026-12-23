// 1. unsafe - compiler cant prove memory safety here, so YOU are responsible
//
// 2. it gives only 5 extra powers:
//     1. dereference a raw pointer
//     2. call an unsafe function
//     3. read/modify a mutable static
//     4. implement an unsafe trait
//     5. read union fields
//
// 2.1 borrow checker and other checks still work inside unsafe
// 2.2 keep unsafe blocks small and write "SAFETY:" comments explaining why its ok

use std::slice;

// 3. safe abstraction: unsafe inside, safe to call from outside
//
// safe rust cant do this: it sees 2 mutable borrows of the same slice,
//                          it doesnt understand that the parts dont overlap
fn split_at_mut(values: &mut [i32], mid: usize) -> (&mut [i32], &mut [i32]) {
    let len = values.len();
    let ptr = values.as_mut_ptr();
    assert!(mid <= len);
    // SAFETY: mid <= len, so both parts are inside the slice and dont overlap
    unsafe {
        (
            slice::from_raw_parts_mut(ptr, mid),
            slice::from_raw_parts_mut(ptr.add(mid), len - mid),
        )
    }
}

// 4. unsafe function: the caller has to keep some promise
/// SAFETY: ptr must point to a valid i32
unsafe fn read(ptr: *const i32) -> i32 {
    // 4.1 you still need an unsafe block inside an unsafe fn
    unsafe { *ptr }
}

// 5. FFI - calling C code, rust cant check it
unsafe extern "C" {
    // "safe" = we promise it can be called without unsafe
    safe fn abs(input: i32) -> i32;
}

// 5.1 the other direction: C calls rust
// no_mangle keeps the name as it is, unsafe because names could collide
#[unsafe(no_mangle)]
pub extern "C" fn call_from_c() {
    println!("called from C");
}

// 6. static - global variable with a fixed address (const can be copied around)
static HELLO: &str = "hello";
// 6.1 mutable static is unsafe: threads could race on it
static mut COUNTER: u32 = 0;

/// SAFETY: call only from one thread at a time
unsafe fn add_to_count(inc: u32) {
    unsafe { COUNTER += inc }
}

// 7. unsafe trait - has a rule the compiler cant verify (like Send and Sync)
unsafe trait Zeroable {}
unsafe impl Zeroable for i32 {}

// 8. union - like a struct, but all fields share the same memory (mostly for C)
union IntOrFloat {
    i: u32,
    f: f32,
}

fn main() {
    let mut num = 5;
    // 9. raw pointers: *const T and *mut T
    //    can be null or dangling, ignore borrow rules, no automatic cleanup
    // 9.1 creating them is safe, only dereferencing is unsafe
    let r1 = &raw const num;
    let r2 = &raw mut num;
    // SAFETY: both point to "num" which is alive
    unsafe {
        *r2 += 1;
        println!("{} {}", *r1, read(r1));
    }

    // 9.2 from a random address: compiles, but reading it is undefined behaviour
    let _bad = 0x012345usize as *const i32;

    let mut v = [1, 2, 3, 4, 5, 6];
    let (a, b) = split_at_mut(&mut v, 3);
    println!("{a:?} {b:?}");

    println!("{}", abs(-3));
    call_from_c();
    println!("{HELLO}");

    // SAFETY: single threaded program
    unsafe {
        add_to_count(3);
        // &raw, because a normal reference to a static mut is denied/warned
        println!("COUNTER: {}", *(&raw const COUNTER));
    }

    let u = IntOrFloat { f: 1.0 };
    // SAFETY: any 4 bytes are a valid u32
    println!("{:#x}", unsafe { u.i });
}

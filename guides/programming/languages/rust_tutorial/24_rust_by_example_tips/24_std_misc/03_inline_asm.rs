// inline assembly, x86_64 only, needs unsafe
#[cfg(target_arch = "x86_64")]
fn main() {
    let x: u64;
    // SAFETY: only copies and adds registers
    unsafe {
        std::arch::asm!(
            "mov {o}, {i}",
            "add {o}, 5",
            i = in(reg) 3u64,
            o = out(reg) x,
        );
    }
    println!("{x}"); // 8
}

#[cfg(not(target_arch = "x86_64"))]
fn main() {}

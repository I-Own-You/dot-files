use std::io::{self, Write};
use std::process::{Command, Stdio};

// run: rustc 02_process_and_args.rs && ./02_process_and_args increase 5
fn main() -> io::Result<()> {
    // 1. arguments, the first one is the program path
    let args: Vec<String> = std::env::args().collect();
    match &args[1..] {
        [cmd, n] if cmd == "increase" => match n.parse::<i32>() {
            Ok(n) => println!("{}", n + 1),
            Err(_) => println!("not a number"),
        },
        _ => println!("usage: increase <n>"),
    }

    // 2. run a program and collect its output (waits for it)
    let out = Command::new("rustc").arg("--version").output()?;
    println!("{} {}", out.status.success(), String::from_utf8_lossy(&out.stdout));

    // 3. pipes: write into stdin of a child process (unix "wc")
    let mut child = Command::new("wc")
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .spawn()?;
    // take() so stdin is closed after writing, else wc waits forever
    child.stdin.take().unwrap().write_all(b"a b c\n")?;
    let out = child.wait_with_output()?; // also prevents zombie processes
    print!("{}", String::from_utf8_lossy(&out.stdout));
    Ok(())
}

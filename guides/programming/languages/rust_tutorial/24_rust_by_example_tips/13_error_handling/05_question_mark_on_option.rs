struct Person {
    job: Option<Job>,
}
struct Job {
    phone: Option<u32>,
}

// 1. "?" works with Option too: returns None early
fn phone(p: &Person) -> Option<u32> {
    p.job.as_ref()?.phone
}

fn main() {
    let p = Person { job: Some(Job { phone: Some(5) }) };
    println!("{:?}", phone(&p));
    // 2. ok_or_else: Option -> Result, the error is built only if needed
    println!("{:?}", phone(&p).ok_or_else(|| String::from("no phone")));
}

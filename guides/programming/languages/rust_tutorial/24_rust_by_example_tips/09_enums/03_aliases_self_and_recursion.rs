enum VeryVerboseOperationName {
    Add,
    Subtract,
}

// 1. variants can be reached through a type alias
type Op = VeryVerboseOperationName;

impl VeryVerboseOperationName {
    fn run(&self, x: i32, y: i32) -> i32 {
        match self {
            // 1.1 "Self" is such an alias too, the most common use
            Self::Add => x + y,
            Self::Subtract => x - y,
        }
    }
}

enum List {
    Next(u32, Box<List>),
    End,
}

fn main() {
    println!("{} {}", Op::Add.run(5, 3), Op::Subtract.run(5, 3));

    // 4. "use Enum::*" imports all variants at once
    use List::*;
    let list = Next(2, Box::new(Next(1, Box::new(End))));
    println!("{}", list);
}

fn main() {
    // 1. one element tuple needs a comma, without it these are just parentheses
    println!("{:?} {:?}", (5u32,), (5u32));

    // 2. tuples can be printed only up to 12 elements
    println!("{:?}", (1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12));
    // println!("{:?}", (1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13)); // error
}

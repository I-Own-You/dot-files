use std::error::Error;
use std::fmt;
use std::num::ParseIntError;

#[derive(Debug)]
enum DoubleError {
    Empty,
    Parse(ParseIntError), // wraps the original error
}

impl fmt::Display for DoubleError {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        match self {
            DoubleError::Empty => write!(f, "empty input"),
            DoubleError::Parse(_) => write!(f, "not a number"),
        }
    }
}
impl Error for DoubleError {
    fn source(&self) -> Option<&(dyn Error + 'static)> {
        match self {
            DoubleError::Empty => None,
            DoubleError::Parse(e) => Some(e),
        }
    }
}
// 1. "?" uses From to convert errors
impl From<ParseIntError> for DoubleError {
    fn from(e: ParseIntError) -> Self {
        DoubleError::Parse(e)
    }
}

fn double(v: &[&str]) -> Result<i32, DoubleError> {
    let first = v.first().ok_or(DoubleError::Empty)?; // Option -> Result
    Ok(first.parse::<i32>()? * 2)
}

// 2. quick way: box any error
fn boxed(s: &str) -> Result<i32, Box<dyn Error>> {
    Ok(s.parse::<i32>()?)
}

// 3. Option<Result> -> Result<Option>
fn maybe(v: &[&str]) -> Result<Option<i32>, ParseIntError> {
    v.first().map(|s| s.parse()).transpose()
}

fn main() {
    println!("{:?}", double(&["21"]));
    for bad in [&[][..], &["x"][..]] {
        if let Err(e) = double(bad) {
            println!("{e}, cause: {:?}", e.source());
        }
    }
    println!("{:?}", boxed("1").ok());
    println!("{:?}", maybe(&[]));
    // 4. panic unwinds the stack by default (drops run),
    //    in Cargo.toml [profile.release] panic = "abort" just kills the process
}

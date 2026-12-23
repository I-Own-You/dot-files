use std::fmt;
use std::str::FromStr;

// 1. From / Into: conversion that cant fail. Implement From, you get Into for free
struct Number(i32);
impl From<i32> for Number {
    fn from(v: i32) -> Self {
        Number(v)
    }
}

// 2. TryFrom / TryInto: conversion that can fail
struct Even(i32);
impl TryFrom<i32> for Even {
    type Error = String;
    fn try_from(v: i32) -> Result<Self, Self::Error> {
        if v % 2 == 0 { Ok(Even(v)) } else { Err(format!("{v} is odd")) }
    }
}

// 3. to string: implement Display, you get .to_string()
impl fmt::Display for Number {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        write!(f, "Number({})", self.0)
    }
}

// 4. from string: implement FromStr, you get .parse()
impl FromStr for Number {
    type Err = std::num::ParseIntError;
    fn from_str(s: &str) -> Result<Self, Self::Err> {
        s.trim().parse().map(Number)
    }
}

fn main() {
    let a: Number = 5.into();
    println!("{a} {}", Number::from(6).to_string());

    let e: Result<Even, _> = 8.try_into() as Result<Even, String>;
    println!("{}", e.map(|e| e.0).unwrap_or(0));
    println!("{:?}", Even::try_from(5).err());

    let p: Number = " 42 ".parse().unwrap();
    println!("{p}");
}

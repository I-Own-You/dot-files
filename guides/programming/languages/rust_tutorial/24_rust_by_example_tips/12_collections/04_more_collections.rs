use std::collections::{BTreeMap, HashMap, HashSet};

// 1. your type can be a HashMap key if it implements Eq + Hash
#[derive(PartialEq, Eq, Hash)]
struct Account<'a> {
    user: &'a str,
    pass: &'a str,
}

fn main() {
    let mut logins = HashMap::new();
    logins.insert(Account { user: "a", pass: "1" }, 100);
    println!("{:?}", logins.get(&Account { user: "a", pass: "1" }));
    // f32/f64 cant be keys: they dont implement Eq

    // 2. HashSet: only unique values
    let a: HashSet<i32> = [1, 2, 3].into();
    let b: HashSet<i32> = [2, 3, 4].into();
    println!("{:?}", a.union(&b));
    println!("{:?}", a.intersection(&b));
    println!("{:?}", a.difference(&b));
    println!("{:?}", a.symmetric_difference(&b));

    // 3. BTreeMap keeps keys sorted
    let t = BTreeMap::from([(2, "b"), (1, "a")]);
    println!("{t:?}");

    // 4. useful slice methods
    let mut v = vec![3, 1, 2, 3];
    v.sort();
    v.dedup();
    println!("{v:?} {}", v.contains(&2));
    for w in v.windows(2) {
        println!("{w:?}");
    }
}

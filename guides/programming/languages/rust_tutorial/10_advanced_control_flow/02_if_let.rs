// if let construction allows to match against a single pattern but ignoring all the other ones;
// its mainly needed to not use match since its too verbose for single case;

// you should use if let only for single cases since it works only with matching 1 pattern,
// but you loose the "exhaustive" pattern matchign of "match" where you must match against all
// posibilities, so which one should you use you must decide yourself.

fn main() {
    let config_max = Some(3u8);
    // straighforward right ? but its kind of, useless for second match since we dont even use it
    match config_max {
        Some(max) => println!("The maximum is configured to be {max}"),
        _ => (),
    }
    // this is way better, riht ?
    //
    // 1. config_max must exist before if let construction and be of Option<T> type in our case,
    //    since we use Some()
    // 2. Some(max) is the pattern we match against
    // 3. max binds to the value inside Some() which then can be used inside the code block
    if let Some(max) = config_max {
        println!("The maximum is configured to be {max}");
    }

    // you can also have an "else" block in "if let" construction which resembles the "catch all"
    // matches in "match" which executes only if the previous "if let" pattern didnt match
    if let Some(max) = config_max {
        println!("The maximum is configured to be {max}");
    } else {
        // do whatever you want with config_max or with anything else
    }

    // "if let" is also an expression so can return values
    let x = Some(5);
    let nr = if let Some(5) = x {
        5
    } else {
        55
    };

    // rust also has "let else":
    // 1. which basically lets you bound a value right away instead of returning it
    // 2. or if the pattern is not matched, returning from it (inside the function it is defined),
    //    so if you are main, you will exit main actaully
    // 3. you can do whatever you want in else but you still have to return from else, actually not
    //    necessarily "return", it just must diverge so that our variable isnt left without a value
    //    since it didnt get a match, so break, continue, return, panic, .etc will work as well
    // 4. you can use let Some(8) = x else {return;} but which means if pattern isnt matched it will
    //    return, usually let else is only used to assign to new variable, so dont really do this
    // 5. let else cannot have a guard, so = x if x <= 5 else { } is not allowed, you need match {},
    //    this applied to if let as well
    let x = Some(8);
    let Some(nr) = x else {
        return;
        // return (); // same as above
        
        // you cannot return None since we are in main() and it expects a unit return type
        // return None;
        
        // a function with Option<T> return type can have a return type of None
    };
    println!("{nr}");

    // if you use if let / let else / match with complex types and for example an enum which,
    // has a tuple variant, you would need Enum::Kind(0,2,5) or Enum::Kind(_,_,_) or even,
    // a more powerful approach, skipping some value Enum::Kind(0,_,5)

    // you can use if condition for enums but only for those which implements PartialEq,
    // this is not a pattern matching thought
    if x == Some(8) {
        println!("true");
    }
    // the above cannot be done if you dont have PartialEq iimplementation but a pattern matching
    // would work just fine
    struct Example(i32);
    let x = Some(Example(8));
    if x == Some(Example(8)) { println!("true"); } // error
}


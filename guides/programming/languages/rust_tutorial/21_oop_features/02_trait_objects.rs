// 1. trait object - "some type which implements this trait", we dont care which one
//
// 1.1 written as a pointer + "dyn" + trait: &dyn Draw, Box<dyn Draw>
// 1.2 the pointer is needed because the size of "dyn Draw" is unknown at compile time
// 1.3 it holds 2 pointers: one to the data, one to a table of the trait methods (vtable)
trait Draw {
    fn draw(&self);
}

struct Button {
    label: String,
}

struct SelectBox {
    options: Vec<String>,
}

impl Draw for Button {
    fn draw(&self) {
        println!("button: {}", self.label);
    }
}

impl Draw for SelectBox {
    fn draw(&self) {
        println!("select box: {:?}", self.options);
    }
}

// 2. different types in the same vector
struct Screen {
    components: Vec<Box<dyn Draw>>,
}

impl Screen {
    fn run(&self) {
        for component in &self.components {
            // 2.1 dynamic dispatch: which "draw" to call is decided at runtime
            component.draw();
        }
    }
}

// 3. the generic version: T is replaced with exactly ONE type per instance
//
// 3.1 static dispatch: faster, the compiler knows the method and can inline it
// 3.2 but you cant mix Button and SelectBox inside the same GenericScreen
struct GenericScreen<T: Draw> {
    components: Vec<T>,
}

fn main() {
    let screen = Screen {
        components: vec![
            Box::new(Button {
                label: String::from("OK"),
            }),
            Box::new(SelectBox {
                options: vec![String::from("Yes"), String::from("No")],
            }),
            // Box::new(String::from("Hi")), // error: String doesnt implement Draw
        ],
    };
    screen.run();

    let buttons = GenericScreen {
        components: vec![Button {
            label: String::from("Cancel"),
        }],
    };
    for button in &buttons.components {
        button.draw();
    }
}

// 4. not every trait can be used with "dyn", it must be "dyn compatible",
//    a method cant:
//                   1. return Self (since types at runtime are erased, its just a type that
//                                   implements some trait, not *that* type)
//
//                   2. have its own generic parameters (generic means at compile time the method is
//                                                       constructed for a specific type, types can be N amount,
//                                                       but they must be known earlier since
//                                                       vtable lookup for method looks for them)

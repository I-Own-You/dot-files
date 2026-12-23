// 1. encapsulation - outside, code uses only the public API and cant touch the internals
//
// 1.1 why: "average" must always match "list", if "list" would be pub,
//          anyone could push into it and "average" would be wrong
mod stats {
    // 2. the struct is pub, but its fields are still private
    #[derive(Default)]
    pub struct AveragedCollection {
        list: Vec<i32>,
        average: f64,
    }

    impl AveragedCollection {
        pub fn add(&mut self, value: i32) {
            self.list.push(value);
            self.update_average();
        }

        pub fn remove(&mut self) -> Option<i32> {
            // "?" returns None right away if the list is empty
            let value = self.list.pop()?;
            self.update_average();
            Some(value)
        }

        // 3. read only access, nobody outside can change it
        pub fn average(&self) -> f64 {
            self.average
        }

        // 4. private, an implementation detail
        fn update_average(&mut self) {
            // 4.1 without this check, an empty list gives 0.0 / 0.0 = NaN
            if self.list.is_empty() {
                self.average = 0.0;
                return;
            }
            let total: i32 = self.list.iter().sum();
            self.average = total as f64 / self.list.len() as f64;
        }
    }
}

fn main() {
    // modules are private by default, thats why we need "mod" to see the effect here
    let mut numbers = stats::AveragedCollection::default();
    numbers.add(2);
    numbers.add(4);
    println!("average = {}", numbers.average()); // 3
    numbers.remove();
    println!("average = {}", numbers.average()); // 2

    // numbers.list.push(1); // error: field "list" is private
}

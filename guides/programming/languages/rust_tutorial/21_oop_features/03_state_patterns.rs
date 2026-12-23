// 1. state pattern - a value behaves differently depending on its internal state
//
// 1.1 example: blog post, Draft -> PendingReview -> Published
// 1.2 only a published post shows its content
//
// 2. below are 2 ways to do the same thing

// ---------------- 1. classic OOP style with trait objects -----------------
mod oop {
    pub struct Post {
        // Option is here only so we can "take()" the state out and own it
        state: Option<Box<dyn State>>,
        content: String,
    }

    impl Post {
        pub fn new() -> Post {
            Post {
                state: Some(Box::new(Draft)),
                content: String::new(),
            }
        }

        pub fn add_text(&mut self, text: &str) {
            self.content.push_str(text);
        }

        // the post doesnt decide anything, it asks the current state
        pub fn content(&self) -> &str {
            self.state.as_ref().unwrap().content(self)
        }

        pub fn request_review(&mut self) {
            if let Some(s) = self.state.take() {
                self.state = Some(s.request_review());
            }
        }

        pub fn approve(&mut self) {
            if let Some(s) = self.state.take() {
                self.state = Some(s.approve());
            }
        }
    }

    trait State {
        // "self: Box<Self>" takes ownership of the old state and returns the new one
        fn request_review(self: Box<Self>) -> Box<dyn State>;
        fn approve(self: Box<Self>) -> Box<dyn State>;

        // default implementation, only Published overrides it
        fn content<'a>(&self, _post: &'a Post) -> &'a str {
            ""
        }
    }

    struct Draft;
    struct PendingReview;
    struct Published;

    impl State for Draft {
        fn request_review(self: Box<Self>) -> Box<dyn State> {
            Box::new(PendingReview)
        }
        fn approve(self: Box<Self>) -> Box<dyn State> {
            self // cant approve a draft, nothing changes
        }
    }

    impl State for PendingReview {
        fn request_review(self: Box<Self>) -> Box<dyn State> {
            self
        }
        fn approve(self: Box<Self>) -> Box<dyn State> {
            Box::new(Published)
        }
    }

    impl State for Published {
        fn request_review(self: Box<Self>) -> Box<dyn State> {
            self
        }
        fn approve(self: Box<Self>) -> Box<dyn State> {
            self
        }
        fn content<'a>(&self, post: &'a Post) -> &'a str {
            &post.content
        }
    }

    // benefit:  adding a state = new struct + impl, Post methods dont change
    // downisde: states know about each other, and there is repeated code
}

// ---------------- 2. rust style, each state is a type ----------------
mod typed {
    pub struct DraftPost {
        content: String,
    }

    pub struct PendingReviewPost {
        content: String,
    }

    pub struct Post {
        content: String,
    }

    impl Post {
        // a new post always starts as a draft
        pub fn new() -> DraftPost {
            DraftPost {
                content: String::new(),
            }
        }

        // only the published post has this method
        pub fn content(&self) -> &str {
            &self.content
        }
    }

    impl DraftPost {
        pub fn add_text(&mut self, text: &str) {
            self.content.push_str(text);
        }

        // "self" (not &self) consumes the draft, it cant be used anymore
        pub fn request_review(self) -> PendingReviewPost {
            PendingReviewPost {
                content: self.content,
            }
        }
    }

    impl PendingReviewPost {
        pub fn approve(self) -> Post {
            Post {
                content: self.content,
            }
        }
    }

    // benefit:   wrong order of steps = compile error, no runtime cost for dyn
    // downside:  you cant keep posts in different states in one Vec without an enum or dyn
}

fn main() {
    let mut post = oop::Post::new();
    post.add_text("I ate a salad");
    post.approve(); // ignored, still a draft
    assert_eq!("", post.content());
    post.request_review();
    post.approve();
    assert_eq!("I ate a salad", post.content());

    let mut draft = typed::Post::new();
    draft.add_text("I ate a salad");
    // draft.content(); // error: no method "content" on DraftPost
    let post = draft.request_review().approve();
    assert_eq!("I ate a salad", post.content());
    println!("both ways work");
}

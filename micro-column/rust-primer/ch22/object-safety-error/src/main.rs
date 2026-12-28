trait Cloneable {
    fn clone_it(&self) -> Self;
}

struct Widget;

impl Cloneable for Widget {
    fn clone_it(&self) -> Self {
        Widget
    }
}

fn main() {
    let items: Vec<Box<dyn Cloneable>> = vec![Box::new(Widget)];

    println!("{}", items.len());
}

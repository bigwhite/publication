use nostd_demo::{describe, mean};

fn main() {
    let data = [1, 2, 3, 4, 5];

    println!("{:?}", mean(&data));
    println!("{}", describe(&data));
    println!("{}", describe(&[]));
}

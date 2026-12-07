struct Temperature {
    celsius: f64,
}

fn main() {
    let temp = Temperature { celsius: 23.5 };
    println!("当前温度：{}", temp);
}

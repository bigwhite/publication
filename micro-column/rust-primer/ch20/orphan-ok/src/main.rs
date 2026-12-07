use std::fmt;

// 情况一：本地 trait + 外部类型 —— 合法
trait Summable {
    fn total(&self) -> i32;
}

impl Summable for Vec<i32> {
    fn total(&self) -> i32 {
        self.iter().sum()
    }
}

// 情况二：外部 trait（Display）+ 本地类型 —— 合法
struct Temperature {
    celsius: f64,
}

impl fmt::Display for Temperature {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        write!(f, "{:.1}°C", self.celsius)
    }
}

fn main() {
    let numbers = vec![1, 2, 3, 4, 5];
    println!("总和：{}", numbers.total());

    let temp = Temperature { celsius: 23.5 };
    println!("当前温度：{}", temp);
}

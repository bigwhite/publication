use std::fmt;

// 试图给外部类型 Vec<i32>（定义在标准库）实现外部 trait Display（也定义在标准库）
impl fmt::Display for Vec<i32> {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        write!(f, "{:?}", self)
    }
}

fn main() {}

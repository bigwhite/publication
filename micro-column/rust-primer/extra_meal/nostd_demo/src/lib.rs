#![no_std]

// no_std 环境下，显式引入 alloc
extern crate alloc;

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

/// 只依赖 core：计算平均值，不进行堆分配。
pub fn mean(xs: &[i32]) -> Option<i32> {
    if xs.is_empty() {
        return None;
    }

    let sum: i32 = xs.iter().sum();
    Some(sum / xs.len() as i32)
}

/// 依赖 alloc：在堆上构造 Vec 和 String。
pub fn describe(xs: &[i32]) -> String {
    let doubled: Vec<i32> = xs.iter().map(|x| x * 2).collect();

    match mean(xs) {
        Some(m) => format!("均值={}，翻倍后={:?}", m, doubled),
        None => String::from("空数据"),
    }
}

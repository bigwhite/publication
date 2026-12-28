trait Draw {
    fn draw(&self) -> String;
}

struct Button;
impl Draw for Button {
    fn draw(&self) -> String {
        "画一个按钮".to_string()
    }
}

struct Checkbox;
impl Draw for Checkbox {
    fn draw(&self) -> String {
        "画一个复选框".to_string()
    }
}

// 泛型函数只能处理"所有元素都是同一个具体类型"的场景
fn draw_all<T: Draw>(items: &[T]) {
    for item in items {
        println!("{}", item.draw());
    }
}

fn main() {
    /*
    let buttons = vec![Button, Button];
    draw_all(&buttons); // 这样没问题，因为都是 Button

    println!("如果想让 Vec 同时装 Button 和 Checkbox，泛型 Vec<T> 根本做不到");
    */
    let items = vec![Button, Checkbox];
    println!("{}", items.len());
}

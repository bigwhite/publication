// 文件位置：ch22/dyn-trait/src/main.rs

trait Draw {
    fn draw(&self) -> String;
}

struct Button {
    label: String,
}
impl Draw for Button {
    fn draw(&self) -> String {
        format!("画一个按钮：[{}]", self.label)
    }
}

struct Checkbox {
    checked: bool,
}
impl Draw for Checkbox {
    fn draw(&self) -> String {
        format!("画一个复选框：{}", if self.checked { "☑" } else { "☐" })
    }
}

struct Slider {
    value: u8,
}
impl Draw for Slider {
    fn draw(&self) -> String {
        format!("画一个滑块，当前值：{}", self.value)
    }
}

// 动态分发：Vec<Box<dyn Draw>> 可以同时装下任意实现了 Draw 的不同类型
fn render_screen(components: &[Box<dyn Draw>]) {
    for component in components {
        println!("{}", component.draw());
    }
}

fn main() {
    let screen: Vec<Box<dyn Draw>> = vec![
        Box::new(Button {
            label: "提交".to_string(),
        }),
        Box::new(Checkbox { checked: true }),
        Box::new(Slider { value: 75 }),
    ];

    render_screen(&screen);
}

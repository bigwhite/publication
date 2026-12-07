trait Summary {
    // 必须实现的方法：只有签名，没有默认实现
    fn author(&self) -> String;

    // 默认方法：提供了默认实现，实现者可以选择直接用，也可以自己重写
    fn summarize(&self) -> String {
        format!("（作者：{} 的默认摘要，暂无详细内容）", self.author())
    }
}

struct Article {
    title: String,
    author: String,
    content: String,
}

impl Summary for Article {
    fn author(&self) -> String {
        self.author.clone()
    }

    // 重写默认方法
    fn summarize(&self) -> String {
        format!(
            "《{}》 by {}：{}...",
            self.title,
            self.author,
            self.content.chars().take(10).collect::<String>()
        )
    }
}

struct Tweet {
    username: String,
    content: String,
}

impl Summary for Tweet {
    fn author(&self) -> String {
        format!("@{}", self.username)
    }
    // 不重写 summarize，直接使用 trait 提供的默认实现
}

fn main() {
    let article = Article {
        title: String::from("Rust第一课"),
        author: String::from("Tony Bai"),
        content: String::from("事不过三，这一次我们一起学Rust"),
    };

    let tweet = Tweet {
        username: String::from("tonybai"),
        content: String::from("刚发布了新一讲！"),
    };

    println!("{}", article.summarize());
    println!("{}", tweet.summarize());
}

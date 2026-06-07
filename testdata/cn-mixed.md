# 中文混合文档

这是一段中文说明文字，其中夹杂了 English words 需要处理。Bionic reading algorithm 只会加粗拉丁字母单词。

## 代码示例

```python
def hello():
    print("这个代码块不应该被处理")
```

中文汉字保持原样，English text gets bolded. 表格也不处理：

| 姓名 | 年龄 | 城市   |
|------|------|--------|
| 张三 | 25   | 北京   |
| 李四 | 30   | Shanghai |

- 列表项中的 English 也应该处理
- 另一条列表项

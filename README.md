# go-indent

给文本每行加固定前缀，最常见的用法是给一段文本整体缩进几格，或给代码块套上注释/引号。空行默认也加前缀；想要干净的"只缩进有内容的行"用 `-nonblank`。

## 装

```bash
go build -o indent ./cmd/indent
```

## 用

```bash
echo "a
b" | ./indent -prefix "  "
#   a
#   b

echo "a

b" | ./indent -prefix ">>" -nonblank
# >>a
#
# >>b
```

参数：
- `-prefix`：每行前缀，默认两个空格
- `-nonblank`：只缩进非空行

## 当库用

```go
import "indent"

indent.Indent("a\nb", "  ")          // "  a\n  b"
indent.IndentNonBlank("a\n\nb", "  ") // "  a\n\n  b"
```

## License

MIT

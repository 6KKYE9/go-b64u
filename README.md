# go-b64u

标准 base64 里的 `+` 和 `/` 在 URL、文件名里是特殊字符，直接塞进去会出事。这个工具用 URL-safe 变体（`-` 和 `_` 代替 `+` 和 `/`），而且默认不带 `=` 填充，可以直接拼进链接或当文件名用。

编解码都能做，解码时带不带填充都认。

## 装

```bash
go build -o b64u ./cmd/b64u
```

## 用

```bash
echo "a/b+c" | ./b64u
# a_b-c（没有 + / =）

echo "a/b+c" | ./b64u | ./b64u -d
# a/b+c
```

参数：
- `-d`：解码模式（默认编码）

## 当库用

```go
import "b64u"

b64u.Encode("a/b+c")          // "a_b-c"
b64u.Decode("a_b-c")          // "a/b+c"
```

## License

MIT

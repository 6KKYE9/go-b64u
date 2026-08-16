package b64u

import (
	"encoding/base64"
	"io"
	"strings"
)

// 编解码都用 RawURLEncoding（不带 = 填充），这样输出能直接塞进 URL 或文件名，
// 也不会出现 + / = 这些需要转义的字符。
var enc = base64.RawURLEncoding
var dec = base64.RawURLEncoding

// Encode 把字符串做 URL 安全的 base64（不带填充 =），方便塞进 URL 或文件名。
func Encode(s string) string {
	return enc.EncodeToString([]byte(s))
}

// Decode 把 Encode 的结果还原。容忍输入里混进来的 = 填充（有些场景会带），
// 统一先剥掉再解，RawURLEncoding 本身不认填充。
func Decode(s string) (string, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimRight(s, "=")
	raw, err := dec.DecodeString(s)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// EncodeReader 从 r 读全部内容再做 URL-safe base64，写到 w。
func EncodeReader(r io.Reader, w io.Writer) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	_, err = w.Write([]byte(enc.EncodeToString(data)))
	return err
}

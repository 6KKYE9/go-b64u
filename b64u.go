package b64u

import (
	"encoding/base64"
	"io"
	"strings"
)

var enc = base64.URLEncoding
var dec = base64.RawURLEncoding

// Encode 把字符串做 URL 安全的 base64（不带填充 =），方便塞进 URL 或文件名。
func Encode(s string) string {
	return enc.EncodeToString([]byte(s))
}

// Decode 把 Encode 的结果还原。接受带或不带填充两种形式。
func Decode(s string) (string, error) {
	s = strings.TrimSpace(s)
	// 可能带了标准填充或没带，统一补到 4 的倍数
	if len(s)%4 != 0 {
		s += strings.Repeat("=", 4-len(s)%4)
	}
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

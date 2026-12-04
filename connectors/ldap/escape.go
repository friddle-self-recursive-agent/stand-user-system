package ldap

import "strings"

// EscapeDN 转义 DN RDN 值中的特殊字符（RFC 4514）：防 uid 含 `,`/`+`/`"` 等构造出越权 DN。
func EscapeDN(v string) string {
	var b strings.Builder
	for _, r := range v {
		switch r {
		case ',', '+', '"', '\\', '<', '>', ';', '=', ' ':
			b.WriteByte('\\')
		}
		if r == 0 {
			b.WriteString("\\00")
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// EscapeFilter 转义 LDAP 搜索过滤器值（RFC 4515）：防过滤器注入——
// 例如 uid=`*)(|(uid=admin))` 会把 user-get 变成全量/他人枚举。
func EscapeFilter(v string) string {
	var b strings.Builder
	for _, r := range v {
		switch r {
		case '*':
			b.WriteString("\\2a")
		case '(':
			b.WriteString("\\28")
		case ')':
			b.WriteString("\\29")
		case '\\':
			b.WriteString("\\5c")
		case 0:
			b.WriteString("\\00")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

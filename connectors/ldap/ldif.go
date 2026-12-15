package ldap

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// ldifToJSON 把 ldapsearch -LLL 的 LDIF 输出解析为 JSON 条目数组（op 标注进结果）。
// 修复（bug#1）：RFC 2849 续行——ldapsearch 对长 member 列表折行为前导空格行，
// 骨架期假定“一行=一条属性”，超长 member 列表会被截断/错切。
// 修复（bug#2）：base64 值（`::`，含中文 cn/非 ASCII 值时 ldapsearch 输出 base64）未解码。
func ldifToJSON(r io.Reader, op, filter string) ([]byte, error) {
	entries, err := readLDIF(r)
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]any{"op": op, "filter": filter, "entries": entries})
}

func readLDIF(r io.Reader) ([]map[string][]string, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	// 先按 RFC 2849 折叠续行（前导空格并接前一行）。
	var logical []string
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, " ") && len(logical) > 0 {
			logical[len(logical)-1] += line[1:]
			continue
		}
		logical = append(logical, line)
	}

	entries := make([]map[string][]string, 0)
	cur := map[string][]string{}
	closeEntry := func() {
		if len(cur) > 0 {
			entries = append(entries, cur)
			cur = map[string][]string{}
		}
	}
	for _, line := range logical {
		idx := strings.Index(line, ":")
		if idx < 0 {
			continue
		}
		attr := strings.ToLower(strings.TrimSpace(line[:idx]))
		if attr == "ref" || attr == "control" || (attr != "dn" && cur["dn"] == nil) {
			continue
		}
		val := line[idx+1:]
		b64 := false
		if strings.HasPrefix(val, ":") {
			b64 = true
			val = val[1:]
		}
		val = strings.TrimSpace(val)
		if b64 {
			dec, derr := base64.StdEncoding.DecodeString(val)
			if derr != nil {
				return nil, fmt.Errorf("LDIF base64 值解码失败 (%s): %v", attr, derr)
			}
			val = string(dec)
		}
		if attr == "dn" {
			closeEntry()
		}
		cur[attr] = append(cur[attr], val)
	}
	closeEntry()

	return entries, nil
}

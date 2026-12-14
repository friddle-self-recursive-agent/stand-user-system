package ldap

// verify_test.go —— 落地验证：
//  1. 纯逻辑单元测试（LDIF 折行/base64 解码、DN 与过滤器转义、参数校验、cli 参数构建）。
//  2. cli 通道端到端：以 stub ldapsearch/ldapwhoami 验证命令构建与输出解析。
//  3. 真实 LDAP 集成测试（环境变量注入凭据，缺省 SKIP，密码零明文进仓）：
//     LDAP_INTEGRATION=1 LDAP_ADDR=... LDAP_ADMIN_DN=... LDAP_ADMIN_PASS=... \
//     LDAP_TEST_UID=... LDAP_TEST_PASS=... go test ./connectors/ldap -run Integration -v
//
// 对照脚本 verify.py 用 python ldap3 独立复测真实服务器三件事。
import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func testConfig() Config {
	return Config{
		Addr: "ldap://localhost:389", BaseDN: "dc=code27,dc=co",
		UsersOU: "cn=users,dc=code27,dc=co", GroupsOU: "cn=groups,dc=code27,dc=co",
		Channel: ChannelCLI, Timeout: 5 * time.Second,
	}
}

// --- 纯逻辑 ---

func TestLDIFContinuationAndBase64(t *testing.T) {
	// 续行 + base64 中文值：骨架期两处 bug 的回归用例。
	in := "dn: uid=friddle.l,cn=users,dc=code27,dc=co\nmail: friddle.l@code27.co\ncn::" +
		" 6ZmI5bCP5piO\nmember: uid=a,cn=users,dc=code27,dc=co\n  \n" +
		"member: uid=b,cn=users,dc=code27,dc=co\n"
	out, err := ldifToJSON(bytes.NewReader([]byte(in)), "user-get", "(uid=friddle.l)")
	if err != nil {
		t.Fatalf("ldifToJSON: %v", err)
	}
	var res struct {
		Entries []map[string][]string `json:"entries"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(res.Entries) != 1 {
		t.Fatalf("want 1 entry, got %d", len(res.Entries))
	}
	e := res.Entries[0]
	if e["cn"][0] != "陈小明" {
		t.Fatalf("base64 cn 解码错误: %q", e["cn"][0])
	}
	if len(e["member"]) != 2 {
		t.Fatalf("续行 member 解析错误: %v", e["member"])
	}
}

func TestEscapeFilterAndDN(t *testing.T) {
	// 过滤器注入回归：uid=`*)(|(uid=admin))` 不得扩散为他人枚举。
	if got, want := EscapeFilter("a*)(|(uid=admin))b"), `a\2a\29\28|\28uid=admin\29\29b`; got != want {
		t.Fatalf("EscapeFilter = %q, want %q", got, want)
	}
	if got := EscapeDN("bad,dn"); got != `bad\,dn` {
		t.Fatalf("EscapeDN = %q", got)
	}
}

func TestParamsValidate(t *testing.T) {
	if err := (Params{}).Validate("user-auth"); err == nil {
		t.Fatal("user-auth 空 password 必须报错")
	}
	if err := (Params{UID: "friddle.l", Password: "x"}).Validate("user-auth"); err != nil {
		t.Fatalf("合法 user-auth 被拒: %v", err)
	}
	if err := (Params{UID: "friddle.l"}).Validate("user-get"); err != nil {
		t.Fatalf("合法 user-get 被拒: %v", err)
	}
	if err := (Params{Filter: "no-paren"}).Validate("user-search"); err == nil {
		t.Fatal("非法过滤器必须报错")
	}
	if err := (Params{Group: "developer"}).Validate("group-members"); err != nil {
		t.Fatalf("合法 group-members 被拒: %v", err)
	}
	if _, err := InvokeConfig(context.Background(), testConfig(), "no-such-op", Params{}); err == nil {
		t.Fatal("未声明 op 必须报错")
	}
}

// --- cli 通道（stub 二进制，验证命令构建与 LDIF 解析链路） ---

func TestCLICHannelWithStub(t *testing.T) {
	bin := t.TempDir()
	sh := func(name, script string) string {
		p := filepath.Join(bin, name)
		if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	sh("ldapwhoami", `#!/bin/sh
# 参数契约：-x -H <addr> -D <userdn> -y <private file>
[ "$1" = "-x" ] && [ "$3" = "ldap://ldap:389" ] || { echo "bad args" >&2; exit 9; }
[ "$4" = "-D" ] && [ "$5" = "uid=friddle.l,cn=users,dc=code27,dc=co" ] || exit 9
if [ "$6" = "-y" ] && [ "$(cat "$7")" = "good-pass" ]; then echo "dn:uid=friddle.l,cn=users,dc=code27,dc=co"; exit 0
else echo "invalid credentials (49)" >&2; exit 49; fi`)
	sh("ldapsearch", `#!/bin/sh
echo "dn: uid=friddle.l,cn=users,dc=code27,dc=co"
echo "uid: friddle.l"
echo "mail: friddle.l@code27.co"`)

	cfg := testConfig()
	cfg.Addr = "ldap://ldap:389"
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	out, err := InvokeConfig(context.Background(), cfg, "user-auth", Params{UID: "friddle.l", Password: "good-pass"})
	if err != nil {
		t.Fatalf("user-auth: %v", err)
	}
	if !bytes.Contains(out, []byte(`"authenticated":true`)) {
		t.Fatalf("user-auth 输出: %s", out)
	}
	out, err = InvokeConfig(context.Background(), cfg, "user-auth", Params{UID: "friddle.l", Password: "bad"})
	if err != nil {
		t.Fatalf("错误密码应返回 authenticated=false 而非 error: %v", err)
	}
	if !bytes.Contains(out, []byte(`"authenticated":false`)) {
		t.Fatalf("bad-pass 输出: %s", out)
	}
	out, err = InvokeConfig(context.Background(), cfg, "user-get", Params{UID: "friddle.l"})
	if err != nil {
		t.Fatalf("user-get: %v", err)
	}
	if !bytes.Contains(out, []byte("friddle.l@code27.co")) {
		t.Fatalf("user-get 输出: %s", out)
	}
}

// --- 真实 LDAP 集成（凭据全经环境变量注入；ldap-utils 本机缺失时跳过，
//     由同目录 verify.py（python ldap3 真实协议）对照复测） ---

func TestIntegrationRealLDAP(t *testing.T) {
	if os.Getenv("LDAP_INTEGRATION") != "1" {
		t.Skip("设 LDAP_INTEGRATION=1 及 LDAP_ADDR/LDAP_ADMIN_DN/LDAP_ADMIN_PASS/LDAP_TEST_UID/LDAP_TEST_PASS 启用真实集成")
	}
	if _, err := exec.LookPath("ldapsearch"); err != nil {
		if _, err := exec.LookPath("ldapwhoami"); err != nil {
			t.Skip("本机无 ldap-utils（ldapsearch/ldapwhoami）——真实协议验证走 verify.py")
		}
	}
	cfg := testConfig()
	cfg.Addr = os.Getenv("LDAP_ADDR")
	cfg.AdminDN = os.Getenv("LDAP_ADMIN_DN")
	cfg.AdminPass = os.Getenv("LDAP_ADMIN_PASS")
	if base := os.Getenv("LDAP_BASE_DN"); base != "" {
		cfg.BaseDN = base
		cfg.UsersOU = "cn=users," + base
		cfg.GroupsOU = "cn=groups," + base
	}
	cfg.Channel = ChannelCLI
	if _, err := exec.LookPath("ldapsearch"); err == nil {
		out, err := InvokeConfig(context.Background(), cfg, "user-get", Params{UID: os.Getenv("LDAP_TEST_UID")})
		if err != nil {
			t.Fatalf("user-get: %v", err)
		}
		t.Logf("user-get: %s", out)
		if !bytes.Contains(out, []byte("mail")) {
			t.Fatalf("user-get 未返回 mail: %s", out)
		}
	}
	out, err := InvokeConfig(context.Background(), cfg, "user-auth", Params{UID: os.Getenv("LDAP_TEST_UID"), Password: os.Getenv("LDAP_TEST_PASS")})
	if err != nil {
		t.Fatalf("user-auth: %v", err)
	}
	if !bytes.Contains(out, []byte(`"authenticated":true`)) {
		t.Fatalf("user-auth 应通过: %s", out)
	}
	out, err = InvokeConfig(context.Background(), cfg, "group-get", Params{Group: "developer"})
	if err != nil {
		t.Fatalf("group-get: %v", err)
	}
	t.Logf("group-get: %s", out)
	if !bytes.Contains(out, []byte("uid=")) {
		t.Fatalf("group-get 应含成员: %s", out)
	}
}

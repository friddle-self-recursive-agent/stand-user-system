#!/usr/bin/env python3
"""verify.py —— connectops-ldap 落地对照验证（真实 LDAP 协议，python ldap3 独立复测）。

复测 Go 实现（Invoke/InvokeConfig）承诺的三件事：
  1. user-auth(uid, password) 正确密码=ok、错误密码=拒绝
  2. user-search/user-get(friddle.l) 返回 dn + mail
  3. group 列出至少一个组（group-get cn=developer 含成员）

凭据全部经环境变量注入，零明文入仓：
  LDAP_ADDR（默认 ldap://localhost:389）
  LDAP_ADMIN_DN / LDAP_ADMIN_PASS（检索绑定）
  LDAP_TEST_UID / LDAP_TEST_PASS（user-auth 对照）

用法： python3 verify.py   （依赖 ldap3：python3 -m pip install ldap3）
"""
import os
import sys

try:
    from ldap3 import Server, Connection
except ImportError:
    sys.exit("需要 ldap3：python3 -m pip install ldap3")

ADDR = os.environ.get("LDAP_ADDR", "ldap://localhost:389")
ADMIN_DN = os.environ.get("LDAP_ADMIN_DN", "")
ADMIN_PASS = os.environ.get("LDAP_ADMIN_PASS", "")
TEST_UID = os.environ.get("LDAP_TEST_UID", "")
TEST_PASS = os.environ.get("LDAP_TEST_PASS", "")

failures = []


def check(name, ok, detail=""):
    print(f"[{'PASS' if ok else 'FAIL'}] {name}  {detail}")
    if not ok:
        failures.append(name)


def search(conn, base, flt, attrs):
    conn.search(base, flt, search_scope="LEVEL", attributes=attrs)
    return conn.entries


s = Server(ADDR, get_info=None)
admin = Connection(s, ADMIN_DN, ADMIN_PASS, auto_bind=True) if ADMIN_DN else Connection(s, auto_bind=True)
print(f"# admin bind -> {ADDR} OK")

# 1) user-auth：正确密码 bind 成功；错误密码 bind 失败
c_ok = Connection(s, f"uid={TEST_UID},cn=users,dc=code27,dc=co", TEST_PASS)
c_ok.bind()
check("user-auth(correct) = ok", c_ok.bound, f"uid={TEST_UID}")
c_bad = Connection(s, f"uid={TEST_UID},cn=users,dc=code27,dc=co", TEST_PASS + "-wrong")
try:
    c_bad.bind()
    bad_rejected = not c_bad.bound
except Exception:
    bad_rejected = True
check("user-auth(wrong) rejected", bad_rejected)
c_ok.unbind()

# 2) user-search/user-get：uid=TEST_UID 返回 dn + mail
ents = search(admin, "cn=users,dc=code27,dc=co", f"(uid={TEST_UID})", ["uid", "cn", "mail"])
check("user-search returns 1 entry", len(ents) == 1, f"count={len(ents)}")
if ents:
    e = ents[0]
    has_mail = bool(e.mail) and "@" in str(e.mail)
    check("user-get dn+mail", has_mail, f"dn={e.entry_dn} mail={e.mail}")

# 3) group：至少一个组，group-get developer 有成员
groups = search(admin, "cn=groups,dc=code27,dc=co", "(objectClass=posixGroup)", ["cn", "member"])
check("groups >= 1", len(groups) >= 1, f"count={len(groups)}")
dev = search(admin, "cn=groups,dc=code27,dc=co", "(cn=developer)", ["member"])
check("group-get developer has members", bool(dev) and bool(dev[0].member),
      f"members={len(dev[0].member.values) if dev and dev[0].member else 0}")
admin.unbind()

print()
if failures:
    sys.exit(f"FAILED: {failures}")
print("ALL PASS")

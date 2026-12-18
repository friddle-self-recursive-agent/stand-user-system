package ldapgateway

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/friddle-self-recursive-agent/stand-user-system/connectors/ldap"
	"gopkg.in/yaml.v3"
)

type Settings struct {
	Listen, Token, Cert, Key string
	LDAP                     ldap.Config
}

var gatewaySecretName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

func Load(path string) (Settings, error) {
	return LoadFrom(path, "/run/secrets/stand-user-system")
}

func LoadFrom(path, secretDir string) (Settings, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Settings{}, fmt.Errorf("读取 LDAP 网关 Scheme: %w", err)
	}
	return decodeGatewayScheme(raw, secretDir)
}

func decodeGatewayScheme(raw []byte, secretDir string) (Settings, error) {
	var doc struct {
		Kind string
		Spec struct {
			Runtime struct {
				UserSystem struct {
					LDAP struct {
						AdminGroup      string `yaml:"adminGroup"`
						Address         string `yaml:"address"`
						BaseDN          string `yaml:"baseDN"`
						UsersOU         string `yaml:"usersOU"`
						GroupsOU        string `yaml:"groupsOU"`
						BindDN          string `yaml:"bindDN"`
						BindPasswordRef string `yaml:"bindPasswordRef"`
						CARef           string `yaml:"caRef"`
						StartTLS        bool   `yaml:"startTLS"`
					}
					LDAPGateway struct {
						Listen         string `yaml:"listen"`
						TokenRef       string `yaml:"tokenRef"`
						CertificateRef string `yaml:"certificateRef"`
						KeyRef         string `yaml:"keyRef"`
					} `yaml:"ldapGateway"`
				} `yaml:"userSystem"`
			}
		}
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil || doc.Kind != "Scheme" {
		return Settings{}, fmt.Errorf("LDAP 网关须加载根 Scheme")
	}
	userSystem := doc.Spec.Runtime.UserSystem
	d, g := userSystem.LDAP, userSystem.LDAPGateway
	if !gatewaySecretName.MatchString(d.AdminGroup) {
		return Settings{}, fmt.Errorf("Scheme 须声明绑定 global/admin 的 LDAP 管理员组")
	}
	endpoint, err := url.Parse(d.Address)
	if err != nil || endpoint.Hostname() == "" || endpoint.User != nil ||
		(endpoint.Scheme != "ldap" && endpoint.Scheme != "ldaps") ||
		d.BaseDN == "" || g.Listen == "" {
		return Settings{}, fmt.Errorf("Scheme 须声明 LDAP 地址、Base DN 和网关监听地址")
	}
	secretPath := func(ref string) (string, error) {
		name, ok := strings.CutPrefix(ref, "secret:")
		if !ok || !gatewaySecretName.MatchString(name) {
			return "", fmt.Errorf("LDAP 网关 Scheme 需要有效的 secret: 引用")
		}
		return filepath.Join(secretDir, name), nil
	}
	readSecret := func(ref string) (string, error) {
		file, err := secretPath(ref)
		if err != nil {
			return "", err
		}
		value, err := os.ReadFile(file)
		if err != nil || len(value) == 0 {
			return "", fmt.Errorf("LDAP 网关无法读取声明的凭据")
		}
		return string(value), nil
	}
	settings := Settings{Listen: g.Listen}
	if settings.Token, err = readSecret(g.TokenRef); err != nil {
		return Settings{}, err
	}
	if settings.Cert, err = secretPath(g.CertificateRef); err != nil {
		return Settings{}, err
	}
	if settings.Key, err = secretPath(g.KeyRef); err != nil {
		return Settings{}, err
	}
	cfg := ldap.Config{Addr: d.Address, BaseDN: d.BaseDN, UsersOU: d.UsersOU, GroupsOU: d.GroupsOU,
		Channel: ldap.ChannelCLI, StartTLS: d.StartTLS, Timeout: 10 * time.Second, AdminDN: d.BindDN}
	if cfg.UsersOU == "" {
		cfg.UsersOU = "cn=users," + cfg.BaseDN
	}
	if cfg.GroupsOU == "" {
		cfg.GroupsOU = "cn=groups," + cfg.BaseDN
	}
	if (d.BindDN == "") != (d.BindPasswordRef == "") {
		return Settings{}, fmt.Errorf("LDAP 网关 Scheme 须成对声明绑定凭据")
	}
	if d.BindPasswordRef != "" {
		if cfg.AdminPass, err = readSecret(d.BindPasswordRef); err != nil {
			return Settings{}, err
		}
	}
	if d.CARef != "" {
		if cfg.CAPEM, err = readSecret(d.CARef); err != nil {
			return Settings{}, err
		}
	}
	settings.LDAP = cfg
	return settings, nil
}

package conf

type GitHubNetworkConf struct {
	DNSResolvers  []string `mapstructure:"dns_resolvers"`
	PublicProxies []string `mapstructure:"public_proxies"`
}

var GitHubNetworkSetting *GitHubNetworkConf

package conf

// OpsSQLConf is file-only configuration for the operator SQL workbench.
// DSN must identify a separately provisioned PostgreSQL login.
type OpsSQLConf struct {
	DSN string `mapstructure:"dsn" json:"-"`
}

var OpsSQLSetting *OpsSQLConf

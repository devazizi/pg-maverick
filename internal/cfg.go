package internal

type Cfg struct {
	EtcdEndpoints       []string
	PodName             string
	ClusterName         string
	PostgresqlConfigDir string
	PostgresqlDataDir   string
}

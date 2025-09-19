package etcd

import (
	"fmt"
	"time"

	etcdClientv3 "go.etcd.io/etcd/client/v3"
)

type EtcdConnector struct {
	Url                []string
	Client             *etcdClientv3.Client
	CurrentClusterName string
	ElectionTTL        int
}

func NewEtcdConnector(urls []string, clusterName string) (*EtcdConnector, error) {
	cli, err := etcdClientv3.New(etcdClientv3.Config{
		Endpoints:   urls,
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to etcd: %w", err)
	}

	return &EtcdConnector{
		Url:                urls,
		Client:             cli,
		CurrentClusterName: clusterName,
		ElectionTTL:        1, // handle failover fast but may cause more frequent elections and have higher overhead
	}, nil
}

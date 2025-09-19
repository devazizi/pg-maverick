package main

import (
	"log"
	"os"
	"pg-maverick/internal"
	"pg-maverick/pkg/etcd"
	"time"
)

func main() {
	cfg := internal.Cfg{
		EtcdEndpoints:       []string{"http://localhost:2379"},
		PostgresqlConfigDir: "/var/lib/pg-maverick/cfg",
		PostgresqlDataDir:   "/var/lib/pg-maverick/data",
		PodName: func() string {
			if v := os.Getenv("POD_NAME"); v != "" {
				return v
			}
			return "withoutName"
		}(),
		ClusterName: func() string {
			if v := os.Getenv("CLUSTER_NAME"); v != "" {
				return v
			}
			return "test-cluster"
		}(),
	}

	cli, err := etcd.NewEtcdConnector(cfg.EtcdEndpoints, cfg.ClusterName)
	if err != nil {
		return
	}

	if err != nil {
		log.Fatalf("Failed to connect to etcd: %v", err)
	}
	defer cli.Client.Close()

	cli.ConsumeLeaderBoard(cfg.PodName, func() {
		for {
			log.Println("I am the leader now.")
			time.Sleep(10 * time.Second)
		}

		// Leader-specific tasks go here
	})
	log.Println("Finished leader tasks.")
}

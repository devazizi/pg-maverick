package etcd

import (
	"context"
	"fmt"
	"go.etcd.io/etcd/client/v3/concurrency"
)

// ConsumeLeaderBoard /**
/**
 * select leader on cluster
 * if leader fails, another pod will be elected as leader
 * job is the function to be executed by the leader
 */
func (C *EtcdConnector) ConsumeLeaderBoard(podName string, job func()) {
	// Implementation for consuming leader board goes here

	session, err := concurrency.NewSession(C.Client, concurrency.WithTTL(1))
	if err != nil {
		panic(err)
	}
	defer session.Close()

	election := concurrency.NewElection(session, fmt.Sprintf("/pg-maverick/%v/leader", C.CurrentClusterName))

	ctx := context.Background()

	if err := election.Campaign(ctx, podName); err != nil {
		panic(err)
	}

	job()
}

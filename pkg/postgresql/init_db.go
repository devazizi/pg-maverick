package postgresql

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"
)

// Generate postgresql.conf from struct
func GenerateConfig(cfg PostgresConfig) string {
	return fmt.Sprintf(`
data_directory = '%s'
listen_addresses = '%s'
port = %d
wal_level = '%s'
max_wal_senders = %d
hot_standby = %t
primary_conninfo = '%s'
`, cfg.DataDir, cfg.ListenAddresses, cfg.Port, cfg.WalLevel, cfg.MaxWalSenders, cfg.HotStandby, cfg.PrimaryConnInfo)
}

// Write config to disk
func WriteConfig(cfg PostgresConfig) error {
	confStr := GenerateConfig(cfg)
	return os.WriteFile(cfg.DataDir+"/postgresql.conf", []byte(confStr), 0644)
}

// Reload PostgreSQL config
func ReloadPostgres(cfg PostgresConfig) error {
	cmd := exec.Command("pg_ctl", "-D", cfg.DataDir, "reload")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Promote a replica to primary
func PromoteReplica(cfg PostgresConfig) error {
	cmd := exec.Command("pg_ctl", "-D", cfg.DataDir, "promote")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Full failover function
func FailoverToReplica(replicaCfg PostgresConfig) error {
	log.Println("Starting failover to replica:", replicaCfg.DataDir)

	// 1. Promote replica
	if err := PromoteReplica(replicaCfg); err != nil {
		return fmt.Errorf("failed to promote replica: %v", err)
	}

	// 2. Update role
	//replicaCfg.Role = "primary"
	replicaCfg.PrimaryConnInfo = "" // no longer follows another node

	// 3. Write updated config
	if err := WriteConfig(replicaCfg); err != nil {
		return fmt.Errorf("failed to write config: %v", err)
	}

	// 4. Reload PostgreSQL to apply config
	if err := ReloadPostgres(replicaCfg); err != nil {
		return fmt.Errorf("failed to reload postgres: %v", err)
	}

	log.Println("Failover complete. Replica is now primary.")
	return nil
}

// Example usage
func main() {
	replicaCfg := PostgresConfig{
		DataDir:         "/var/lib/postgresql/data",
		Port:            5432,
		ListenAddresses: "*",
		WalLevel:        "replica",
		MaxWalSenders:   10,
		HotStandby:      true,
		PrimaryConnInfo: "host=pg-0 user=replica password=replica",
		//Role:            "replica",
	}

	// Simulate failover
	if err := FailoverToReplica(replicaCfg); err != nil {
		log.Fatal(err)
	}

	// Keep the program alive to simulate sidecar
	for {
		time.Sleep(10 * time.Second)
	}
}

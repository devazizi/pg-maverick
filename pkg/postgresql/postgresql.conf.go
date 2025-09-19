package postgresql

type PostgresConfig struct {
	// General settings
	DataDir            string `json:"data_dir"`         // e.g., /var/lib/postgresql/data
	ListenAddresses    string `json:"listen_addresses"` // e.g., "*"
	Port               int    `json:"port"`             // e.g., 5432
	MaxConnections     int    `json:"max_connections"`
	SharedBuffers      string `json:"shared_buffers"`       // e.g., "128MB"
	WorkMem            string `json:"work_mem"`             // e.g., "4MB"
	MaintenanceWorkMem string `json:"maintenance_work_mem"` // e.g., "64MB"
	MaxWalSenders      int    `json:"max_wal_senders"`      // for replication
	WalLevel           string `json:"wal_level"`            // e.g., "replica"
	ArchiveMode        bool   `json:"archive_mode"`
	ArchiveCommand     string `json:"archive_command"`
	HotStandby         bool   `json:"hot_standby"` // enable read on replica

	// Authentication
	SuperUser           string `json:"superuser"`
	Password            string `json:"password"`
	ReplicationUser     string `json:"replication_user"`
	ReplicationPassword string `json:"replication_password"`

	// Replication (for replica nodes)
	PrimaryConnInfo   string `json:"primary_conninfo"`              // e.g., "host=pg-0 user=replica password=xxx"
	RecoveryTargetLSN string `json:"recovery_target_lsn,omitempty"` // optional for WAL catchup

	// Logging
	LogDestination   string `json:"log_destination"` // e.g., "stderr"
	LoggingCollector bool   `json:"logging_collector"`
	LogDirectory     string `json:"log_directory"`
	LogFilename      string `json:"log_filename"`
	LogMinMessages   string `json:"log_min_messages"` // e.g., "INFO"

	// Optional HA/Sidecar fields
	IsPrimary  bool   `json:"is_primary"` // managed by sidecar
	CurrentLSN string `json:"current_lsn"`
	LagBytes   int64  `json:"lag_bytes"`
}

// Example of default config
func DefaultPostgresConfig() PostgresConfig {
	return PostgresConfig{
		DataDir:             "/var/lib/postgresql/data",
		ListenAddresses:     "*",
		Port:                5432,
		MaxConnections:      100,
		SharedBuffers:       "128MB",
		WorkMem:             "4MB",
		MaintenanceWorkMem:  "64MB",
		MaxWalSenders:       10,
		WalLevel:            "replica",
		ArchiveMode:         false,
		HotStandby:          true,
		SuperUser:           "postgres",
		Password:            "postgres",
		ReplicationUser:     "replica",
		ReplicationPassword: "replica",
		LogDestination:      "stderr",
		LoggingCollector:    true,
		LogDirectory:        "log",
		LogFilename:         "postgresql.log",
		LogMinMessages:      "INFO",
	}
}

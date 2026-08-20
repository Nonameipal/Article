package configs

type PostgresParams struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
}

type AppParams struct {
	ServerURL  string
	ServerName string
	PortRun    string
	GinMode    string
}

type UploadParams struct {
	MaxImageSizeMB int64
	MaxVideoSizeMB int64
	UploadTimeout  int
	UploadDir      string
}

type Configs struct {
	AppParams      AppParams
	PostgresParams PostgresParams
	UploadParams   UploadParams
}


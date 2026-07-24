package configs

import (
	"log"
	"os"
	"strconv"
)

type Config struct {
	natsAddress                        string
	natsMtlsAddress                    string
	registrationReqTimeoutMilliseconds int64
	maxRegistrationRetries             int8
	nodeIdDirPath                      string
	nodeIdFileName                     string
	grpcServerAddress                  string
	serfBindAddress                    string
	serfBindPort                       int
	bootstrapToken                     string
	nodeType                           string
	certPath                           string
	keyPath                            string
	caCertPath                         string
}

func (c *Config) NatsAddress() string {
	return c.natsAddress
}

func (c *Config) NatsMtlsAddress() string {
	return c.natsMtlsAddress
}

func (c *Config) RegistrationReqTimeoutMilliseconds() int64 {
	return c.registrationReqTimeoutMilliseconds
}

func (c *Config) MaxRegistrationRetries() int8 {
	return c.maxRegistrationRetries
}

func (c *Config) NodeIdDirPath() string {
	return c.nodeIdDirPath
}

func (c *Config) NodeIdFileName() string {
	return c.nodeIdFileName
}

func (c *Config) GrpcServerAddress() string {
	return c.grpcServerAddress
}

func (c *Config) SerfBindAddress() string {
	return c.serfBindAddress
}

func (c *Config) SerfBindPort() int {
	return c.serfBindPort
}

func (c *Config) BootstrapToken() string {
	return c.bootstrapToken
}

func (c *Config) NodeType() string {
	return c.nodeType
}

func (c *Config) CertPath() string {
	return c.certPath
}

func (c *Config) KeyPath() string {
	return c.keyPath
}

func (c *Config) CACertPath() string {
    return c.caCertPath
}

func NewFromEnv() (*Config, error) {
	registrationReqTimeoutMilliseconds, err := strconv.Atoi(os.Getenv("REGISTRATION_REQ_TIMEOUT_MILLISECONDS"))
	if err != nil {
		log.Println(err)
		registrationReqTimeoutMilliseconds = 5000
	}
	maxRegistrationRetries, err := strconv.Atoi(os.Getenv("MAX_REGISTRATION_RETRIES"))
	if err != nil {
		log.Println(err)
		maxRegistrationRetries = 5
	}
	serfBindPort, err := strconv.Atoi(os.Getenv("BIND_PORT"))
	if err != nil {
		log.Println(err)
		serfBindPort = 7946
	}
	return &Config{
		natsAddress:                        os.Getenv("NATS_ADDRESS"),
		natsMtlsAddress:                    os.Getenv("NATS_MTLS_ADDRESS"),
		registrationReqTimeoutMilliseconds: int64(registrationReqTimeoutMilliseconds),
		maxRegistrationRetries:             int8(maxRegistrationRetries),
		nodeIdDirPath:                      os.Getenv("NODE_ID_DIR_PATH"),
		nodeIdFileName:                     os.Getenv("NODE_ID_FILE_NAME"),
		grpcServerAddress:                  os.Getenv("STAR_ADDRESS"),
		serfBindAddress:                    os.Getenv("BIND_ADDRESS"),
		serfBindPort:                       serfBindPort,
		bootstrapToken:                     os.Getenv("BOOTSTRAP_TOKEN"),
		nodeType:                           os.Getenv("NODE_TYPE"),
		certPath:                           os.Getenv("CERT_PATH"),
		keyPath:                            os.Getenv("KEY_PATH"),
		caCertPath: 												os.Getenv("CA_CERT_PATH"),
	}, nil
}

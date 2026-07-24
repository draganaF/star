package startup

import (
	"fmt"

	natsgo "github.com/nats-io/nats.go"
)

func NewNatsConn(address string) (*natsgo.Conn, error) {
	return natsgo.Connect(fmt.Sprintf("nats://%s", address))
}

func NewNatsConnTLS(address, caCertPath string) (*natsgo.Conn, error) {
	return natsgo.Connect(
		fmt.Sprintf("tls://%s", address),
		natsgo.RootCAs(caCertPath),
	)
}

func NewNatsConnMTLS(address, caCertPath, certPath, keyPath string) (*natsgo.Conn, error) {
	return natsgo.Connect(
		fmt.Sprintf("tls://%s", address),
		natsgo.RootCAs(caCertPath),
		natsgo.ClientCert(certPath, keyPath),
	)
}

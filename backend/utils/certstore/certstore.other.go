//go:build !windows

package certstore

import (
	"crypto/tls"
	"errors"
)

func LoadServerCertificate(expectedCN string) (*tls.Certificate, error) {
	return nil, errors.New("Windows certificate store is only supported on Windows")
}

package certstore

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"

	"elogika.vsb.cz/backend/initializers"
	pkcs12 "software.sslmate.com/src/go-pkcs12"
)

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil || !os.IsNotExist(err)
}

func LoadCertByPath(certFile string, keyFile string) (*tls.Certificate, error) {
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, err
	}

	cert.Leaf, _ = x509.ParseCertificate(cert.Certificate[0])
	return &cert, nil
}

func LoadCertCommon(certPath *string, certTP *string) (*tls.Certificate, error) {
	switch initializers.GlobalAppConfig.CERTMODE {
	case "STORE":
		if initializers.GlobalAppConfig.CERTNAME == nil {
			return nil, fmt.Errorf("CERTNAME variable must be specified")
		}

		return LoadServerCertificate(*initializers.GlobalAppConfig.CERTNAME)
	case "PFX":
		// load PFX
		pfxData, err := os.ReadFile(*certPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read PFX file: %w", err)
		}

		// Replace "pfx-password" with the password you used when exporting
		privateKey, cert, caCerts, err := pkcs12.DecodeChain(pfxData, *initializers.GlobalAppConfig.CERTPASS)
		if err != nil {
			return nil, fmt.Errorf("failed to decode PFX file: %w", err)
		}

		// Build tls.Certificate
		tlsCert := tls.Certificate{
			PrivateKey: privateKey,
			Leaf:       cert,
			Certificate: [][]byte{
				cert.Raw,
			},
		}
		// include CA chain if present
		for _, c := range caCerts {
			tlsCert.Certificate = append(tlsCert.Certificate, c.Raw)
		}
		return &tlsCert, nil
	case "PAIR":
		certFile := *certPath + ".crt"
		keyFile := *certPath + ".key"

		if fileExists(certFile) && fileExists(keyFile) {
			return LoadCertByPath(certFile, keyFile)
		} else {
			return nil, fmt.Errorf("One or both files of certificate pair are missing")
		}
	default:
		return nil, fmt.Errorf("CERTMODE variable must be either of STORE, PFX, PAIR")
	}
}

//go:build windows

package certstore

import (
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"log"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	nCryptSilentFlag = 0x00000040
	bCryptPadPss     = 0x00000008
	bCryptPadPkcs1   = 0x00000002
)

var (
	nCrypt         = windows.MustLoadDLL("ncrypt.dll")
	nCryptSignHash = nCrypt.MustFindProc("NCryptSignHash")
)

// LoadServerCertificate načte certifikát jednou při startu.
// Pokud certifikát neexistuje nebo je expirovaný, vrátí chybu.
func LoadServerCertificate(expectedCN string) (*tls.Certificate, error) {
	storeNamePtr, err := windows.UTF16PtrFromString("MY")
	if err != nil {
		return nil, err
	}

	store, err := windows.CertOpenStore(
		windows.CERT_STORE_PROV_SYSTEM,
		0,
		uintptr(0),
		windows.CERT_SYSTEM_STORE_LOCAL_MACHINE,
		uintptr(unsafe.Pointer(storeNamePtr)),
	)
	if err != nil {
		return nil, fmt.Errorf("CertOpenStore failed: %w", err)
	}
	defer windows.CertCloseStore(store, 0)

	now := time.Now()
	var (
		bestCertContext *windows.CertContext
		bestParsedCert  *x509.Certificate
		pPrevCert       *windows.CertContext
	)

	// Procházení certifikátů v úložišti
	for {
		certContext, err := windows.CertEnumCertificatesInStore(store, pPrevCert)
		if err != nil || certContext == nil {
			break
		}
		pPrevCert = certContext

		raw := bytes.Clone(unsafe.Slice(certContext.EncodedCert, certContext.Length))
		parsed, err := x509.ParseCertificate(raw)
		if err != nil {
			continue
		}

		// Shoda CN
		if !strings.EqualFold(parsed.Subject.CommonName, expectedCN) {
			continue
		}

		// Ignorovat expirované
		if now.Before(parsed.NotBefore) || now.After(parsed.NotAfter) {
			continue
		}

		// Při více shodách vzít ten s nejdelší platností
		if bestParsedCert == nil || parsed.NotAfter.After(bestParsedCert.NotAfter) {
			dupCtx := windows.CertDuplicateCertificateContext(certContext)
			if bestCertContext != nil {
				_ = windows.CertFreeCertificateContext(bestCertContext)
			}
			bestCertContext = dupCtx
			bestParsedCert = parsed
		}
	}

	if bestCertContext == nil {
		return nil, fmt.Errorf("No valid certificate found in Local Machine for CN: '%s'", expectedCN)
	}

	log.Printf("[TLS INFO] Certificate loaded: CN=%s (valid until: %s, serial: %X)",
		bestParsedCert.Subject.CommonName,
		bestParsedCert.NotAfter.Format("2006-01-02 15:04:05"),
		bestParsedCert.SerialNumber,
	)

	// Sestavení kompletního řetězce (Leaf + Intermediate) pro Apple / Safari klienty
	chainBytes, err := buildCertificateChain(bestCertContext)
	if err != nil {
		log.Printf("[TLS WARN] Failed to build certificate chain, using leaf as fallback: %v", err)
		chainBytes = [][]byte{bestParsedCert.Raw}
	}

	signer := &cngSigner{
		certContext: bestCertContext,
		parsedCert:  bestParsedCert,
	}

	runtime.SetFinalizer(signer, func(s *cngSigner) {
		if s.certContext != nil {
			_ = windows.CertFreeCertificateContext(s.certContext)
		}
	})

	return &tls.Certificate{
		Certificate: chainBytes,
		PrivateKey:  signer,
		Leaf:        bestParsedCert,
	}, nil
}

func buildCertificateChain(leafContext *windows.CertContext) ([][]byte, error) {
	var chainPara windows.CertChainPara
	chainPara.Size = uint32(unsafe.Sizeof(chainPara))

	var chainContext *windows.CertChainContext

	err := windows.CertGetCertificateChain(
		windows.Handle(0),
		leafContext,
		nil,
		leafContext.Store,
		&chainPara,
		0,
		uintptr(0),
		&chainContext,
	)
	if err != nil {
		return nil, fmt.Errorf("CertGetCertificateChain selhal: %w", err)
	}
	defer windows.CertFreeCertificateChain(chainContext)

	if chainContext.ChainCount == 0 {
		return nil, fmt.Errorf("certificate chain not found")
	}

	simpleChain := *chainContext.Chains
	numElements := int(simpleChain.NumElements)
	elements := unsafe.Slice(simpleChain.Elements, numElements)

	var certChainBytes [][]byte
	for i := 0; i < numElements; i++ {
		element := elements[i]
		rawCert := bytes.Clone(unsafe.Slice(element.CertContext.EncodedCert, element.CertContext.Length))

		parsed, err := x509.ParseCertificate(rawCert)
		if err == nil {
			isRoot := bytes.Equal(parsed.RawIssuer, parsed.RawSubject)
			if isRoot && i > 0 {
				continue // Root CA v TLS handshake vynecháme
			}
		}

		certChainBytes = append(certChainBytes, rawCert)
	}

	return certChainBytes, nil
}

type cngSigner struct {
	certContext *windows.CertContext
	parsedCert  *x509.Certificate
}

func (s *cngSigner) Public() crypto.PublicKey {
	return s.parsedCert.PublicKey
}

func (s *cngSigner) Sign(_ io.Reader, digest []byte, opts crypto.SignerOpts) ([]byte, error) {
	var (
		privateKey windows.Handle
		keySpec    uint32
		callerFree bool
	)

	err := windows.CryptAcquireCertificatePrivateKey(
		s.certContext,
		windows.CRYPT_ACQUIRE_CACHE_FLAG|windows.CRYPT_ACQUIRE_SILENT_FLAG|windows.CRYPT_ACQUIRE_ONLY_NCRYPT_KEY_FLAG,
		nil,
		&privateKey,
		&keySpec,
		&callerFree,
	)
	if err != nil {
		return nil, fmt.Errorf("CryptAcquireCertificatePrivateKey selhal: %w", err)
	}

	var flags uint32 = nCryptSilentFlag
	var paddingInfo unsafe.Pointer

	switch opt := opts.(type) {
	case *rsa.PSSOptions:
		flags |= bCryptPadPss
		alg, _ := windows.UTF16PtrFromString(hashToCNG(opt.Hash))
		saltLen := opt.SaltLength
		if saltLen == rsa.PSSSaltLengthEqualsHash {
			saltLen = opt.Hash.Size()
		}
		paddingInfo = unsafe.Pointer(&struct {
			pszAlgId *uint16
			cbSalt   uint32
		}{pszAlgId: alg, cbSalt: uint32(saltLen)})

	default:
		flags |= bCryptPadPkcs1
		alg, _ := windows.UTF16PtrFromString(hashToCNG(opts.HashFunc()))
		paddingInfo = unsafe.Pointer(&struct {
			pszAlgId *uint16
		}{pszAlgId: alg})
	}

	var size uint32
	ret, _, _ := nCryptSignHash.Call(
		uintptr(privateKey),
		uintptr(paddingInfo),
		uintptr(unsafe.Pointer(&digest[0])),
		uintptr(len(digest)),
		0, 0,
		uintptr(unsafe.Pointer(&size)),
		uintptr(flags),
	)
	if ret != 0 {
		return nil, fmt.Errorf("NCryptSignHash (size) selhal: %#x", ret)
	}

	sig := make([]byte, size)
	ret, _, _ = nCryptSignHash.Call(
		uintptr(privateKey),
		uintptr(paddingInfo),
		uintptr(unsafe.Pointer(&digest[0])),
		uintptr(len(digest)),
		uintptr(unsafe.Pointer(&sig[0])),
		uintptr(size),
		uintptr(unsafe.Pointer(&size)),
		uintptr(flags),
	)
	if ret != 0 {
		return nil, fmt.Errorf("NCryptSignHash (sign) selhal: %#x", ret)
	}

	return sig, nil
}

func hashToCNG(h crypto.Hash) string {
	switch h {
	case crypto.SHA256:
		return "SHA256"
	case crypto.SHA384:
		return "SHA384"
	case crypto.SHA512:
		return "SHA512"
	default:
		return "SHA256"
	}
}

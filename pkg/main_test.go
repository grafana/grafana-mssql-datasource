package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"testing"
	"time"
)

// Some SQL Server instances (e.g. SQL Server 2017) present self-signed
// certificates with a negative serial number. Go >= 1.23 rejects those when
// parsing unless GODEBUG=x509negativeserial=1 is in effect for the binary.
func TestParseCertificateWithNegativeSerial(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(0x7f),
		Subject:      pkix.Name{CommonName: "sql.example.test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}

	// Turn the DER INTEGER 0x7f (02 01 7f) into 0xff (02 01 ff), i.e. serial -1.
	// The signature is no longer valid, which is irrelevant for parsing.
	needle := []byte{0x02, 0x01, 0x7f}
	i := bytes.Index(der, needle)
	if i < 0 {
		t.Fatal("serial number not found in certificate")
	}
	der[i+2] = 0xff

	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("certificate with negative serial number must be accepted: %v", err)
	}
	if cert.SerialNumber.Sign() >= 0 {
		t.Fatalf("expected negative serial, got %v", cert.SerialNumber)
	}
}

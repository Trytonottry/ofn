package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Trytonottry/ofn/internal/identity"
	"github.com/Trytonottry/ofn/internal/node"
)

const defaultCertificateValidity = 365 * 24 * time.Hour

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "ofnctl: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: ofnctl <identity|tls|config|metadata> <command> [options]")
	}
	switch args[0] {
	case "identity":
		return runIdentity(args[1:], stdout, stderr)
	case "tls":
		return runTLS(args[1:], stdout, stderr)
	case "config":
		return runConfig(args[1:], stdout, stderr)
	case "metadata":
		return runMetadata(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		fmt.Fprintln(stdout, "Usage: ofnctl <identity|tls|config|metadata> <command> [options]")
		fmt.Fprintln(stdout, "  identity init       generate a Domain ID and Ed25519 metadata key pair")
		fmt.Fprintln(stdout, "  tls init            generate a dual-purpose TLS certificate and private key")
		fmt.Fprintln(stdout, "  tls fingerprint     print a certificate's SHA-256 SPKI fingerprint")
		fmt.Fprintln(stdout, "  config check        validate ofnd configuration, TLS keys, and state")
		fmt.Fprintln(stdout, "  metadata publish    sign and queue a metadata announcement")
		fmt.Fprintln(stdout, "  metadata withdraw   sign and queue a metadata withdrawal")
		return nil
	default:
		return fmt.Errorf("unknown command group %q", args[0])
	}
}

func runIdentity(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] != "init" {
		return errors.New("usage: ofnctl identity init -dir DIR")
	}
	flags := flag.NewFlagSet("identity init", flag.ContinueOnError)
	flags.SetOutput(stderr)
	directory := flags.String("dir", "/etc/ofn/identity", "output directory")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("identity init does not accept positional arguments")
	}
	if err := os.MkdirAll(*directory, 0o700); err != nil {
		return fmt.Errorf("create identity directory: %w", err)
	}

	domainID, err := identity.NewDomainID()
	if err != nil {
		return fmt.Errorf("generate Domain ID: %w", err)
	}
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return fmt.Errorf("generate metadata signing key: %w", err)
	}
	files := []struct {
		name string
		data []byte
		mode os.FileMode
	}{
		{name: "domain-id", data: []byte(domainID.String() + "\n"), mode: 0o600},
		{name: "metadata-signing.key", data: privateKey, mode: 0o600},
		{name: "metadata-signing.pub", data: publicKey, mode: 0o644},
	}
	created := make([]string, 0, len(files))
	for _, file := range files {
		path := filepath.Join(*directory, file.name)
		if err := writeExclusive(path, file.data, file.mode); err != nil {
			for _, createdPath := range created {
				_ = os.Remove(createdPath)
			}
			return fmt.Errorf("write %s: %w", path, err)
		}
		created = append(created, path)
	}
	fmt.Fprintf(stdout, "Domain ID: %s\n", domainID.String())
	fmt.Fprintf(stdout, "Metadata public key: %s\n", filepath.Join(*directory, "metadata-signing.pub"))
	fmt.Fprintf(stdout, "Metadata private key: %s\n", filepath.Join(*directory, "metadata-signing.key"))
	fmt.Fprintln(stdout, "Private key format: raw 64-byte Ed25519 private key")
	return nil
}

func runTLS(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: ofnctl tls <init|fingerprint> [options]")
	}
	switch args[0] {
	case "init":
		flags := flag.NewFlagSet("tls init", flag.ContinueOnError)
		flags.SetOutput(stderr)
		directory := flags.String("dir", "/etc/ofn/tls", "output directory")
		commonName := flags.String("common-name", "ofn-gateway", "TLS certificate subject common name")
		validity := flags.Duration("validity", defaultCertificateValidity, "certificate validity period")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if flags.NArg() != 0 {
			return errors.New("tls init does not accept positional arguments")
		}
		if *validity <= 0 || *validity > 5*365*24*time.Hour {
			return errors.New("TLS certificate validity must be greater than zero and at most five years")
		}
		if strings.TrimSpace(*commonName) == "" {
			return errors.New("TLS common name must not be empty")
		}
		return generateTLS(*directory, *commonName, *validity, stdout)
	case "fingerprint":
		flags := flag.NewFlagSet("tls fingerprint", flag.ContinueOnError)
		flags.SetOutput(stderr)
		certificatePath := flags.String("cert", "", "PEM-encoded X.509 certificate")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if flags.NArg() != 0 || *certificatePath == "" {
			return errors.New("usage: ofnctl tls fingerprint -cert CERT.pem")
		}
		certificate, err := readCertificate(*certificatePath)
		if err != nil {
			return err
		}
		fingerprint := sha256.Sum256(certificate.RawSubjectPublicKeyInfo)
		fmt.Fprintln(stdout, hex.EncodeToString(fingerprint[:]))
		return nil
	default:
		return fmt.Errorf("unknown tls command %q", args[0])
	}
}

func generateTLS(directory, commonName string, validity time.Duration, stdout io.Writer) error {
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return fmt.Errorf("create TLS directory: %w", err)
	}
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return fmt.Errorf("generate TLS key: %w", err)
	}
	now := time.Now().UTC()
	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serial, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return fmt.Errorf("generate certificate serial: %w", err)
	}
	template := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: commonName},
		NotBefore:             now.Add(-5 * time.Minute),
		NotAfter:              now.Add(validity),
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
	}
	certificateDER, err := x509.CreateCertificate(rand.Reader, template, template, publicKey, privateKey)
	if err != nil {
		return fmt.Errorf("create self-signed TLS certificate: %w", err)
	}
	privateDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return fmt.Errorf("encode TLS private key: %w", err)
	}
	certificatePEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificateDER})
	privatePEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateDER})
	certificatePath := filepath.Join(directory, "tls.crt")
	privateKeyPath := filepath.Join(directory, "tls.key")
	if err := writeExclusive(privateKeyPath, privatePEM, 0o600); err != nil {
		return fmt.Errorf("write TLS private key: %w", err)
	}
	if err := writeExclusive(certificatePath, certificatePEM, 0o644); err != nil {
		_ = os.Remove(privateKeyPath)
		return fmt.Errorf("write TLS certificate: %w", err)
	}
	fingerprint := sha256.Sum256(mustParseCertificate(certificateDER).RawSubjectPublicKeyInfo)
	fmt.Fprintf(stdout, "TLS certificate: %s\n", certificatePath)
	fmt.Fprintf(stdout, "TLS private key: %s\n", privateKeyPath)
	fmt.Fprintf(stdout, "Peer SPKI SHA-256: %s\n", hex.EncodeToString(fingerprint[:]))
	fmt.Fprintln(stdout, "Certificate usages: serverAuth, clientAuth")
	return nil
}

func mustParseCertificate(der []byte) *x509.Certificate {
	certificate, err := x509.ParseCertificate(der)
	if err != nil {
		panic(err)
	}
	return certificate
}

func readCertificate(path string) (*x509.Certificate, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read certificate: %w", err)
	}
	block, _ := pem.Decode(data)
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, errors.New("certificate file must contain a PEM CERTIFICATE block")
	}
	certificate, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse certificate: %w", err)
	}
	return certificate, nil
}

func runConfig(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] != "check" {
		return errors.New("usage: ofnctl config check -config FILE")
	}
	flags := flag.NewFlagSet("config check", flag.ContinueOnError)
	flags.SetOutput(stderr)
	configPath := flags.String("config", "/etc/ofn/ofnd.json", "path to the ofnd JSON configuration")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("config check does not accept positional arguments")
	}
	loaded, err := node.LoadConfig(*configPath)
	if err != nil {
		return err
	}
	if _, err := tls.LoadX509KeyPair(loaded.TLSCertificateFile, loaded.TLSPrivateKeyFile); err != nil {
		return fmt.Errorf("load local TLS key pair: %w", err)
	}
	if _, err := node.New(loaded, nil); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "configuration, TLS key pair, and metadata state are valid")
	return nil
}

func writeExclusive(path string, data []byte, mode os.FileMode) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return err
	}
	return nil
}

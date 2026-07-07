// Package kafka wraps franz-go's kadm admin client with just the
// operations the TUI needs: listing groups, reading/writing committed
// offsets, and listing earliest/latest offsets.
package kafka

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/sasl"
	"github.com/twmb/franz-go/pkg/sasl/plain"
	"github.com/twmb/franz-go/pkg/sasl/scram"
)

// Properties is a parsed client config file: security.protocol,
// sasl.mechanism, sasl.username/sasl.password (or sasl.jaas.config, for
// interop with client-config files written for the Java CLI), and
// ssl.ca.location / ssl.certificate.location / ssl.key.location /
// ssl.insecure.skip.verify.
type Properties map[string]string

// LoadProperties parses a Java-style "key=value" properties file. An empty
// path returns an empty (plaintext, no-auth) config.
func LoadProperties(path string) (Properties, error) {
	props := Properties{}
	if path == "" {
		return props, nil
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening config file: %w", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		idx := strings.IndexAny(line, "=:")
		if idx < 0 {
			continue
		}
		props[strings.TrimSpace(line[:idx])] = strings.TrimSpace(line[idx+1:])
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}
	return props, nil
}

// ResolveBootstrapServers returns whichever bootstrap servers should be
// used: the explicitly given value if non-empty, otherwise bootstrap.servers
// from the config file. This is what lets a single config file fully
// describe a cluster (dev/test/prod), so switching clusters can be just
// switching which file is given, with no separate bootstrap-server input.
func ResolveBootstrapServers(props Properties) (string, error) {
	resolved := strings.TrimSpace(props["bootstrap.servers"])
	if resolved == "" {
		return "", fmt.Errorf("no bootstrap servers given")
	}
	return resolved, nil
}

// BuildOpts turns bootstrap servers + parsed properties into franz-go
// client options, wiring up TLS and/or SASL as requested by
// security.protocol. bootstrapServers wins over the config file's
// bootstrap.servers if both are given.
func BuildOpts(props Properties) (string, []kgo.Opt, error) {
	resolved, err := ResolveBootstrapServers(props)
	if err != nil {
		return "", nil, err
	}

	seeds := strings.Split(resolved, ",")
	for i := range seeds {
		seeds[i] = strings.TrimSpace(seeds[i])
	}
	opts := []kgo.Opt{kgo.SeedBrokers(seeds...)}

	protocol := strings.ToUpper(props["security.protocol"])
	needsTLS := protocol == "SSL" || protocol == "SASL_SSL"
	needsSASL := protocol == "SASL_PLAINTEXT" || protocol == "SASL_SSL"

	if needsTLS {
		tlsConfig, err := buildTLSConfig(props)
		if err != nil {
			return "", nil, err
		}
		opts = append(opts, kgo.DialTLSConfig(tlsConfig))
	}

	if needsSASL {
		mechanism, err := buildSASL(props)
		if err != nil {
			return "", nil, err
		}
		opts = append(opts, kgo.SASL(mechanism))
	}

	return resolved, opts, nil
}

func buildTLSConfig(props Properties) (*tls.Config, error) {
	tlsConfig := &tls.Config{}

	if props["ssl.insecure.skip.verify"] == "true" {
		tlsConfig.InsecureSkipVerify = true
	}

	if caPath := props["ssl.ca.location"]; caPath != "" {
		caCert, err := os.ReadFile(caPath)
		if err != nil {
			return nil, fmt.Errorf("reading ssl.ca.location: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(caCert) {
			return nil, fmt.Errorf("no certificates found in ssl.ca.location %q", caPath)
		}
		tlsConfig.RootCAs = pool
	}

	certPath := props["ssl.certificate.location"]
	keyPath := props["ssl.key.location"]
	if certPath != "" && keyPath != "" {
		cert, err := tls.LoadX509KeyPair(certPath, keyPath)
		if err != nil {
			return nil, fmt.Errorf("loading client certificate: %w", err)
		}
		tlsConfig.Certificates = []tls.Certificate{cert}
	}

	return tlsConfig, nil
}

var (
	jaasUserRe = regexp.MustCompile(`username="([^"]*)"`)
	jaasPassRe = regexp.MustCompile(`password="([^"]*)"`)
)

func buildSASL(props Properties) (sasl.Mechanism, error) {
	user := props["sasl.username"]
	pass := props["sasl.password"]

	// Interop: fall back to parsing a Java-style sasl.jaas.config string,
	// so a client-config file written for the Java CLI can be reused here.
	if (user == "" || pass == "") && props["sasl.jaas.config"] != "" {
		jaas := props["sasl.jaas.config"]
		if m := jaasUserRe.FindStringSubmatch(jaas); len(m) == 2 {
			user = m[1]
		}
		if m := jaasPassRe.FindStringSubmatch(jaas); len(m) == 2 {
			pass = m[1]
		}
	}

	if user == "" || pass == "" {
		return nil, fmt.Errorf("SASL auth requires sasl.username/sasl.password (or a sasl.jaas.config containing username=\"...\" password=\"...\")")
	}

	switch mechanism := strings.ToUpper(props["sasl.mechanism"]); mechanism {
	case "", "PLAIN":
		return plain.Auth{User: user, Pass: pass}.AsMechanism(), nil
	case "SCRAM-SHA-256":
		return scram.Auth{User: user, Pass: pass}.AsSha256Mechanism(), nil
	case "SCRAM-SHA-512":
		return scram.Auth{User: user, Pass: pass}.AsSha512Mechanism(), nil
	default:
		return nil, fmt.Errorf("unsupported sasl.mechanism %q (supported: PLAIN, SCRAM-SHA-256, SCRAM-SHA-512)", mechanism)
	}
}

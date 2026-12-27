package main

import (
	"testing"

	"gopkg.in/yaml.v2"
)

func TestRedisTLSDefaultsToEnabled(t *testing.T) {
	var cfg Config
	if err := yaml.Unmarshal([]byte("redis:\n  host: 127.0.0.1\n  port: \"6379\"\n"), &cfg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !redisUsesTLS(&cfg) {
		t.Fatal("expected TLS to stay enabled when tls is omitted")
	}
	if redisOptions(&cfg).TLSConfig == nil {
		t.Fatal("expected TLS config when tls is omitted")
	}
}

func TestRedisTLSCanBeDisabled(t *testing.T) {
	var cfg Config
	if err := yaml.Unmarshal([]byte("redis:\n  host: 127.0.0.1\n  port: \"6379\"\n  tls: false\n"), &cfg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if redisUsesTLS(&cfg) {
		t.Fatal("expected TLS to be disabled when tls: false")
	}
	if redisOptions(&cfg).TLSConfig != nil {
		t.Fatal("expected no TLS config when tls: false")
	}
}

func TestRedisTLSExplicitTrue(t *testing.T) {
	var cfg Config
	if err := yaml.Unmarshal([]byte("redis:\n  host: 127.0.0.1\n  port: \"6379\"\n  tls: true\n"), &cfg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !redisUsesTLS(&cfg) {
		t.Fatal("expected TLS to be enabled when tls: true")
	}
	if redisOptions(&cfg).TLSConfig == nil {
		t.Fatal("expected TLS config when tls: true")
	}
}

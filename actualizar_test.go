package main

import "testing"

func TestVersionMayor(t *testing.T) {
	if !versionMayor("v1.2.0", "v1.1.9") || versionMayor("v1.0.0", "v1.0.0") || versionMayor("v1.0", "v1.0.1") || !versionMayor("v2", "v1.9.9") {
		t.Fatal("comparación de versiones incorrecta")
	}
}

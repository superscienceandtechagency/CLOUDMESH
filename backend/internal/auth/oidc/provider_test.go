package oidc

import "testing"

func TestAudienceContains(t *testing.T) {
	if !audienceContains("cloudmesh-bff-local", "cloudmesh-bff-local") {
		t.Fatal("string audience rejected")
	}
	if !audienceContains([]interface{}{"other", "cloudmesh-bff-local"}, "cloudmesh-bff-local") {
		t.Fatal("array audience rejected")
	}
	if audienceContains([]interface{}{"other"}, "cloudmesh-bff-local") {
		t.Fatal("unexpected audience accepted")
	}
}

func TestPKCEChallengeDeterministic(t *testing.T) {
	if PKCEChallenge("challenge-verifier") != PKCEChallenge("challenge-verifier") {
		t.Fatal("PKCE challenge not deterministic")
	}
}

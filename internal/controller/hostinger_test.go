/*
Copyright 2025 Ross Golder.
*/

package controller

import (
	"testing"

	rbacv1 "k8s.io/api/rbac/v1"
)

func TestCrossplaneRulesDropsCoreGroups(t *testing.T) {
	rules := []rbacv1.PolicyRule{
		{APIGroups: []string{"instance.m.hostinger.crossplane.io"}, Resources: []string{"instances"}, Verbs: []string{"get"}},
		{APIGroups: []string{""}, Resources: []string{"secrets"}, Verbs: []string{"*"}},
		{APIGroups: []string{"coordination.k8s.io"}, Resources: []string{"leases"}, Verbs: []string{"*"}},
	}
	got := crossplaneRules(rules)
	if len(got) != 1 {
		t.Fatalf("got %d rules, want 1 (only the provider API group)", len(got))
	}
	if got[0].APIGroups[0] != "instance.m.hostinger.crossplane.io" {
		t.Fatalf("got API group %q", got[0].APIGroups[0])
	}
}

func TestWithVerbsReplacesVerbs(t *testing.T) {
	rules := []rbacv1.PolicyRule{
		{APIGroups: []string{"instance.m.hostinger.crossplane.io"}, Resources: []string{"instances"}, Verbs: []string{"*"}},
	}
	got := withVerbs(rules, []string{"get", "list", "watch"})
	if len(got) != 1 {
		t.Fatalf("got %d rules, want 1", len(got))
	}
	if len(got[0].Verbs) != 3 {
		t.Fatalf("got verbs %v, want get/list/watch", got[0].Verbs)
	}
	if rules[0].Verbs[0] != "*" {
		t.Fatal("withVerbs mutated the input rule verbs")
	}
}

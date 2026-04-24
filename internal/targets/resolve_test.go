package targets

import (
	"testing"

	"github.com/joshuagrant/cockpit/pkg/models"
)

func TestFromBundleHost(t *testing.T) {
	b := models.Bundle{Hosts: []models.Host{{ID: "g", SSH: "r@g", Label: "G"}}}
	r, e := FromBundle(b, Host, "g")
	if e != nil || r.Host.SSH != "r@g" {
		t.Fatalf("%#v, %v", r, e)
	}
}

func TestInferKind(t *testing.T) {
	_, e := InferKind(models.WorkspaceTemplate{ID: "a", TargetTypes: []string{"host"}})
	if e != nil {
		t.Fatal(e)
	}
	_, e2 := InferKind(models.WorkspaceTemplate{ID: "a", TargetTypes: []string{"h", "h2"}})
	if e2 == nil {
		t.Fatal("expected err for multiple")
	}
}

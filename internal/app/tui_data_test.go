package app

import (
	"testing"

	"github.com/joshuagrant/cockpit/pkg/models"
)

func TestLoadUITargetsShapesRegistriesForPicker(t *testing.T) {
	b := &models.Bundle{
		Hosts: []models.Host{
			{ID: "z", Label: "Zed", SSH: "root@z", Tags: []string{"last"}},
			{ID: "a", SSH: "root@a"},
		},
		Clusters: []models.Cluster{
			{ID: "homelab", Label: "Home Lab", KubeContext: "homelab"},
		},
		Projects: []models.Project{
			{ID: "app", Label: "App", Path: "/src/app"},
		},
	}
	got := loadUITargets(b)
	if len(got["host"]) != 2 {
		t.Fatalf("hosts = %d, want 2", len(got["host"]))
	}
	if got["host"][0].ID != "a" || got["host"][0].Label != "a" || got["host"][0].Detail != "root@a" {
		t.Fatalf("first host = %#v", got["host"][0])
	}
	if got["cluster"][0].Detail != "homelab" {
		t.Fatalf("cluster detail = %q", got["cluster"][0].Detail)
	}
	if got["project"][0].Detail != "/src/app" {
		t.Fatalf("project detail = %q", got["project"][0].Detail)
	}
}

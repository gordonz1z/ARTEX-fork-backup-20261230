package db

import "testing"

func TestAccessProfileIsCompanyScoped(t *testing.T) {
	p := AccessProfile{
		Companies: map[int64]CompanyAccess{
			7: {CompanyID: 7, Permissions: []string{"finding.view", "finding.status.manage"}},
		},
	}
	if !p.Has(7, "finding.status.manage") {
		t.Fatal("expected permission in company 7")
	}
	if p.Has(8, "finding.view") {
		t.Fatal("permission leaked into another company")
	}
	if p.CanAccessAll([]int64{7, 8}, "finding.view") {
		t.Fatal("multi-company resource accepted without access to every company")
	}
	if p.CanAccessAll(nil, "finding.view") {
		t.Fatal("unassigned resource must remain administrator-only")
	}
}

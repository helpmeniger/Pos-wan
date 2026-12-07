package firewall

import "testing"

func TestParseStatusAndRules(t *testing.T) {
	out := "\ufeff" + `{"profiles":[{"name":"Domain","enabled":true,"inbound":"Block"},{"name":"Public","enabled":false,"inbound":"Block"}],
"ours":[{"name":"MARWA-ALLOW-PROXY","display":"MARWA proxy","enabled":true,"action":"Allow","dir":"Inbound","ports":"8880,8443","proto":"TCP","program":"C:\\MARWA\\marwa-server-manager.exe","group":"MARWA Server Manager"}],
"related":[{"name":"mysqld","enabled":true,"action":"Allow","dir":"Inbound","ports":"Any","remote":"Any"},
{"name":"blk","enabled":true,"action":"Block","dir":"Inbound","ports":"8000-8010"},
{"name":"out","enabled":true,"action":"Allow","dir":"Outbound","ports":"5432","remote":"Any"}]}`
	s, err := ParseStatus([]byte(out))
	if err != nil {
		t.Fatal(err)
	}
	if s.AllEnabled() {
		t.Fatal("profil Public désactivé non détecté")
	}
	if !s.Ours[0].Ours || !s.AllowsInbound(8443, `C:\MARWA\marwa-server-manager.exe`) {
		t.Fatal("règle MARWA non reconnue")
	}
	if len(s.ExposingRules(3306)) != 1 {
		t.Fatal("exposition MySQL non détectée")
	}
	if len(s.ExposingRules(5432)) != 1 { // via the inbound "Any" rule only
		t.Fatalf("règles exposant 5432 : %v", s.ExposingRules(5432))
	}
	if len(s.BlockingRules(8005)) != 1 || len(s.BlockingRules(8011)) != 0 {
		t.Fatal("plage de ports")
	}
}

func TestRuleNameAndDBRefused(t *testing.T) {
	if RuleName("ALLOW", []int{80, 443}) == "" {
		t.Fatal("nom vide")
	}
	if _, err := (&Manager{}).AllowInbound(nil, []int{3306}, "x", "x"); err == nil {
		t.Fatal("ouverture du port MySQL acceptée")
	}
}

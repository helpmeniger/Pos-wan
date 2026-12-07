package sysinfo

import "testing"

func TestEdition(t *testing.T) {
	cases := []struct {
		build, pt int
		name      string
		server    bool
		ok        bool
	}{
		{22631, 1, "Windows 11", false, true},
		{19045, 1, "Windows 10", false, true},
		{9600, 1, "Windows (version non prise en charge)", false, false},
		{14393, 3, "Windows Server 2016", true, true},
		{17763, 3, "Windows Server 2019", true, true},
		{20348, 2, "Windows Server 2022", true, true},
		{26100, 3, "Windows Server 2025", true, true},
		{9600, 3, "Windows Server (version non prise en charge)", true, false},
	}
	for _, c := range cases {
		n, s, ok := Edition(c.build, c.pt)
		if n != c.name || s != c.server || ok != c.ok {
			t.Errorf("Edition(%d,%d)=%q,%v,%v", c.build, c.pt, n, s, ok)
		}
	}
}

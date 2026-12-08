package main

import "testing"

func TestParseBoottime(t *testing.T) {
	boot, ok := parseBoottime("{ sec = 1700000000, usec = 12345 } Tue Nov 14 22:13:20 2023")
	if !ok {
		t.Fatal("expected a boot time")
	}
	if boot.Unix() != 1700000000 {
		t.Errorf("boot = %d, want 1700000000", boot.Unix())
	}
	if _, ok := parseBoottime("garbage"); ok {
		t.Error("expected garbage to fail")
	}
}

func TestParseVMStat(t *testing.T) {
	pageSize, pages, ok := parseVMStat(`Mach Virtual Memory Statistics: (page size of 16384 bytes)
Pages free:                               15432.
Pages active:                            452311.
Pages inactive:                          402111.
Pages speculative:                         8231.
`)
	if !ok {
		t.Fatal("expected vm_stat to parse")
	}
	if pageSize != 16384 {
		t.Errorf("page size = %d, want 16384", pageSize)
	}
	if want := uint64(15432 + 402111 + 8231); pages != want {
		t.Errorf("pages = %d, want %d", pages, want)
	}
}

func TestParseSwapUsage(t *testing.T) {
	used, total, ok := parseSwapUsage("total = 2048.00M  used = 122.25M  free = 1925.75M  (encrypted)")
	if !ok {
		t.Fatal("expected swap usage to parse")
	}
	if total != 2048<<20 {
		t.Errorf("total = %d, want %d", total, 2048<<20)
	}
	if used != uint64(122.25*(1<<20)) {
		t.Errorf("used = %d", used)
	}
}

func TestParsePmsetBatt(t *testing.T) {
	percent, state, ok := parsePmsetBatt(`Now drawing from 'Battery Power'
 -InternalBattery-0 (id=4653155)	87%; discharging; 4:12 remaining present: true`)
	if !ok {
		t.Fatal("expected battery to parse")
	}
	if percent != 87 || state != "Discharging" {
		t.Errorf("percent = %d, state = %q", percent, state)
	}
}

func TestParseSystemJSONAppleSilicon(t *testing.T) {
	data := []byte(`{
		"SPHardwareDataType": [{
			"machine_name": "MacBook Pro",
			"machine_model": "Mac17,2",
			"chip_type": "Apple M5",
			"physical_memory": "32 GB"
		}],
		"SPDisplaysDataType": [{
			"sppci_model": "Apple M5",
			"_spdisplays_resolution": "3456 x 2234 @ 120.00Hz"
		}]
	}`)

	profile := parseSystemJSON(data)
	if profile.chip != "Apple M5" {
		t.Errorf("chip = %q", profile.chip)
	}
	if profile.machine != "MacBook Pro" || profile.model != "Mac17,2" {
		t.Errorf("machine = %q model = %q", profile.machine, profile.model)
	}
	if profile.resolution != "3456x2234 @ 120 Hz" {
		t.Errorf("resolution = %q", profile.resolution)
	}
	if len(profile.gpus) != 1 || profile.gpus[0] != "Apple M5" {
		t.Errorf("gpus = %v", profile.gpus)
	}
}

func TestParseSystemJSONIntel(t *testing.T) {
	data := []byte(`{"SPHardwareDataType":[{"machine_name":"MacBook Pro","machine_model":"MacBookPro16,1","cpu_type":"Intel Core i7-9750H CPU @ 2.60GHz"}],"SPDisplaysDataType":[{"sppci_model":"AMD Radeon Pro 5300M"}]}`)

	profile := parseSystemJSON(data)
	if profile.chip != "Intel Core i7-9750H CPU @ 2.60GHz" {
		t.Errorf("chip = %q", profile.chip)
	}
	if len(profile.gpus) != 1 || profile.gpus[0] != "AMD Radeon Pro 5300M" {
		t.Errorf("gpus = %v", profile.gpus)
	}
}

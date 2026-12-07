package main

import (
	"reflect"
	"testing"
)

func testFields() []field {
	return []field{
		{Key: "OS", Values: []string{"Arch Linux"}},
		{Key: "Kernel", Values: []string{"6.11"}},
		{Key: "Shell", Values: []string{"zsh"}},
		{Key: "CPU", Values: []string{"Ryzen"}},
		{Key: "GPU", Values: []string{"RTX 3050"}},
		{Key: "Memory", Values: []string{"8 GiB"}},
		{Key: "Local IP", Values: []string{"192.168.1.2"}},
	}
}

func keys(fields []field) []string {
	out := make([]string, len(fields))
	for i, f := range fields {
		out[i] = f.Key
	}
	return out
}

func TestApplyStructure(t *testing.T) {
	fields := testFields()

	tests := []struct {
		name string
		spec string
		want []string
	}{
		{"default", "", []string{"OS", "Kernel", "Shell", "CPU", "GPU", "Memory", "Local IP"}},
		{"explicit order", "cpu:os:kernel", []string{"CPU", "OS", "Kernel"}},
		{"alias", "ip:mem", []string{"Local IP", "Memory"}},
		{"remove", "all:-gpu", []string{"OS", "Kernel", "Shell", "CPU", "Memory", "Local IP"}},
		{"min keyword", "min", []string{"OS", "Kernel", "Shell", "CPU", "Memory"}},
		{"unknown ignored", "os:nonsense", []string{"OS"}},
		{"case and comma", "OS, Kernel", []string{"OS", "Kernel"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := keys(applyStructure(fields, tt.spec))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("applyStructure(%q) = %v, want %v", tt.spec, got, tt.want)
			}
		})
	}
}

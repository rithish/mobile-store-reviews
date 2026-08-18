package config

import "testing"

func TestResolveAppName(t *testing.T) {
	tests := []struct {
		name string
		cfg  AppConfig
		want string
	}{
		{
			name: "explicit name wins",
			cfg:  AppConfig{Name: "BusLane", AppStoreSlug: "ignored-slug", GooglePlayPackage: "in.redbus.android"},
			want: "BusLane",
		},
		{
			name: "slug is title-cased with hyphens expanded",
			cfg:  AppConfig{AppStoreSlug: "buslane-bus-tickets", GooglePlayPackage: "in.redbus.android"},
			want: "Buslane Bus Tickets",
		},
		{
			name: "package is the last resort, verbatim",
			cfg:  AppConfig{GooglePlayPackage: "in.redbus.android"},
			want: "in.redbus.android",
		},
		{
			name: "nothing configured yields empty",
			cfg:  AppConfig{},
			want: "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ResolveAppName(tc.cfg); got != tc.want {
				t.Errorf("ResolveAppName() = %q, want %q", got, tc.want)
			}
		})
	}
}

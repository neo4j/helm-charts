package neo4j_admin

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBackupAddressResolutionFlags(t *testing.T) {
	const discoveryHelp = "      --remote-address-resolution[=true|false]"
	const modernHelp = discoveryHelp + "\n      --parallel-download[=true|false]"

	for _, tt := range []struct {
		name        string
		discovery   string
		help        string
		want        []string
		unsupported bool
	}{
		{name: "default uses configured endpoints", help: modernHelp, want: []string{
			"--remote-address-resolution=false", "--parallel-download=false",
		}},
		{name: "explicitly disabled", discovery: "false", help: modernHelp, want: []string{
			"--remote-address-resolution=false", "--parallel-download=false",
		}},
		{name: "opt in to discovery", discovery: "true", help: modernHelp, want: []string{
			"--remote-address-resolution=true", "--parallel-download=false",
		}},
		{name: "discovery only CLI", discovery: "true", help: discoveryHelp, want: []string{
			"--remote-address-resolution=true",
		}},
		{name: "legacy CLI"},
		{name: "unsupported opt in", discovery: "true", unsupported: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("REMOTE_ADDRESS_RESOLUTION", tt.discovery)
			flags, err := getBackupCommandFlags("first-admin:6362,second-admin:6362", tt.help)
			if tt.unsupported {
				require.ErrorContains(t, err, "does not support --remote-address-resolution")
				return
			}
			require.NoError(t, err)
			require.Equal(t, []string{"database", "backup", "--from=first-admin:6362", "--from=second-admin:6362"}, flags[:4])

			var addressFlags []string
			for _, flag := range flags {
				if strings.HasPrefix(flag, "--remote-address-resolution") || strings.HasPrefix(flag, "--parallel-download") {
					addressFlags = append(addressFlags, flag)
				}
			}
			require.Equal(t, tt.want, addressFlags)
		})
	}
}

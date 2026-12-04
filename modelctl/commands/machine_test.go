package commands

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/canonical/inference-snaps/modelctl/v2/internal/testfixtures"
	"github.com/canonical/lscompute/pkg/machine"
	"github.com/canonical/lscompute/pkg/machine/device/pci"
	"go.yaml.in/yaml/v4"
)

func Example_machineCommand_printMachineJson() {
	cmd := machineCommand{format: "json"}
	info, err := testfixtures.Machine("dummy-machine")
	if err != nil {
		panic(err)
	}
	machineDetails := NewMachineDetails(info)
	if err := cmd.printMachineJson(*machineDetails); err != nil {
		panic(err)
	}

	// Output:
	// {
	//   "cpus": [
	//     {
	//       "architecture": "amd64",
	//       "manufacturer-id": "GenuineIntel",
	//       "flags": [
	//         "fpu",
	//         "vme",
	//         "de"
	//       ]
	//     }
	//   ],
	//   "memory": {
	//     "total-ram": 67012501504,
	//     "total-swap": 0
	//   },
	//   "disks": [
	//     {
	//       "path": "/var/lib/snapd/snaps",
	//       "total": 1006451294208,
	//       "avail": 943543738368
	//     }
	//   ],
	//   "devices": [
	//     {
	//       "bus": "pci",
	//       "slot": "0000:00:00.0",
	//       "bus-number": "0x0",
	//       "device-class": "0x600",
	//       "vendor-id": "0x8086",
	//       "device-id": "0x4637",
	//       "subvendor-id": "0x103C",
	//       "subdevice-id": "0x89C6",
	//       "vendor-name": "Intel Corporation",
	//       "subvendor-name": "Hewlett-Packard Company"
	//     }
	//   ]
	// }

}

func Example_machineCommand_printMachineYaml() {
	cmd := machineCommand{format: "yaml"}
	info, err := testfixtures.Machine("dummy-machine")
	if err != nil {
		panic(err)
	}
	machineDetails := NewMachineDetails(info)
	if err := cmd.printMachineYaml(*machineDetails); err != nil {
		panic(err)
	}

	// Output:
	// cpus:
	//     - architecture: amd64
	//       manufacturer-id: GenuineIntel
	//       flags: [fpu, vme, de]
	// memory:
	//     total-ram: 62.4G
	//     total-swap: "0"
	// disks:
	//     - path: /var/lib/snapd/snaps
	//       total: 937.3G
	//       avail: 878.7G
	// devices:
	//     - bus: pci
	//       slot: "0000:00:00.0"
	//       bus-number: "0x0"
	//       device-class: "0x600"
	//       vendor-id: "0x8086"
	//       device-id: "0x4637"
	//       subvendor-id: "0x103C"
	//       subdevice-id: "0x89C6"
	//       vendor-name: Intel Corporation
	//       subvendor-name: Hewlett-Packard Company
}

func Test_newPciAdditionalDeviceProperties_invalidVRAM(t *testing.T) {
	stderr, err := os.CreateTemp(t.TempDir(), "stderr-*")
	if err != nil {
		t.Fatal(err)
	}
	originalStderr := os.Stderr
	os.Stderr = stderr
	t.Cleanup(func() {
		os.Stderr = originalStderr
		stderr.Close()
	})

	properties := newPciAdditionalDeviceProperties(map[string]any{"vram": "8G"})
	if properties != nil {
		t.Errorf("expected nil properties for invalid VRAM, got %+v", properties)
	}

	output, err := os.ReadFile(stderr.Name())
	if err != nil {
		t.Fatal(err)
	}
	want := "Warning: it was not possible to parse VRAM value: expected uint64, got string (8G).\n"
	if string(output) != want {
		t.Errorf("warning = %q, want %q", output, want)
	}
}

func TestMachineNvidiaDriverVersion(t *testing.T) {
	tests := []struct {
		name       string
		properties map[string]any
		wantDriver bool
	}{
		{
			name:       "driver version only",
			properties: map[string]any{"nvidia-driver-version": "580.159.03"},
			wantDriver: true,
		},
		{
			name: "driver version with other properties",
			properties: map[string]any{
				"nvidia-driver-version": "580.159.03",
				"compute-capability":    "8.6",
				"vram":                  uint64(12 * 1024 * 1024 * 1024),
			},
			wantDriver: true,
		},
		{
			name:       "driver version absent",
			properties: map[string]any{"compute-capability": "8.6"},
		},
	}
	formats := []struct {
		name      string
		marshal   func(any) ([]byte, error)
		unmarshal func([]byte, any) error
	}{
		{name: "json", marshal: json.Marshal, unmarshal: json.Unmarshal},
		{name: "yaml", marshal: yaml.Marshal, unmarshal: yaml.Unmarshal},
	}

	for _, tt := range tests {
		for _, format := range formats {
			t.Run(tt.name+"/"+format.name, func(t *testing.T) {
				info := &machine.Machine{PCIDevices: []pci.Device{{Bus: "pci", AdditionalProperties: tt.properties}}}
				output, err := format.marshal(NewMachineDetails(info))
				if err != nil {
					t.Fatal(err)
				}
				var decoded struct {
					Devices []struct {
						AdditionalProperties map[string]any `json:"additional-properties" yaml:"additional-properties"`
					} `json:"devices" yaml:"devices"`
				}
				if err := format.unmarshal(output, &decoded); err != nil {
					t.Fatal(err)
				}
				if len(decoded.Devices) != 1 {
					t.Fatalf("got %d devices, want 1", len(decoded.Devices))
				}
				props := decoded.Devices[0].AdditionalProperties
				version, ok := props["nvidia-driver-version"]
				if ok != tt.wantDriver {
					t.Fatalf("driver version present = %t, want %t; output: %s", ok, tt.wantDriver, output)
				}
				if tt.wantDriver && version != "580.159.03" {
					t.Errorf("driver version = %v, want 580.159.03", version)
				}
				if tt.properties["compute-capability"] != nil && props["compute-capability"] != "8.6" {
					t.Errorf("compute capability = %v, want 8.6", props["compute-capability"])
				}
			})
		}
	}
}

func Test_printMachine_unknownFormat(t *testing.T) {
	cmd := machineCommand{format: "xml"}
	info := &machine.Machine{}

	err := cmd.printMachine(*NewMachineDetails(info))
	if err == nil || err.Error() != `unknown format "xml"` {
		t.Errorf("expected error 'unknown format \"xml\"', got %v", err)
	}
}

package commands

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/canonical/inference-snaps/modelctl/v2/internal/testfixtures"
	"github.com/canonical/lscompute/pkg/machine"
	"github.com/canonical/lscompute/pkg/machine/device/pci"
	"github.com/canonical/lscompute/pkg/machine/device/pci/amd"
	"github.com/canonical/lscompute/pkg/machine/device/pci/intel"
	"github.com/canonical/lscompute/pkg/machine/device/pci/nvidia"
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

func Test_newPciAdditionalDeviceProperties(t *testing.T) {
	tests := []struct {
		name  string
		props any
		want  *PciAdditionalDeviceProperties
	}{
		{
			name:  "Intel",
			props: &intel.GpuProperties{Vram: 8},
			want:  &PciAdditionalDeviceProperties{Vram: 8},
		},
		{
			name:  "AMD",
			props: &amd.GpuProperties{Vram: 8, Microarchitecture: "gfx1032"},
			want:  &PciAdditionalDeviceProperties{Vram: 8, Microarchitecture: "gfx1032"},
		},
		{
			name: "NVIDIA",
			props: &nvidia.GpuProperties{
				Vram:              8,
				ComputeCapability: "8.9",
				DriverVersion:     "580.95.05",
			},
			want: &PciAdditionalDeviceProperties{
				Vram:              8,
				ComputeCapability: "8.9",
				DriverVersion:     "580.95.05",
			},
		},

		{name: "unknown properties", props: struct{}{}},
		{name: "nil properties"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := newPciAdditionalDeviceProperties(test.props)
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("newPciAdditionalDeviceProperties() = %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestMachineNvidiaDriverVersion(t *testing.T) {
	tests := []struct {
		name       string
		properties any
		wantDriver bool
	}{
		{
			name:       "driver version only",
			properties: &nvidia.GpuProperties{DriverVersion: "580.159.03"},
			wantDriver: true,
		},
		{
			name: "driver version with other properties",
			properties: &nvidia.GpuProperties{
				DriverVersion:     "580.159.03",
				ComputeCapability: "8.6",
				Vram:              uint64(12 * 1024 * 1024 * 1024),
			},
			wantDriver: true,
		},
		{
			name:       "driver version absent",
			properties: &nvidia.GpuProperties{ComputeCapability: "8.6"},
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
				version, ok := props["driver-version"]
				if ok != tt.wantDriver {
					t.Fatalf("driver-version present = %t, want %t; output: %s", ok, tt.wantDriver, output)
				}
				if tt.wantDriver && version != "580.159.03" {
					t.Errorf("driver version = %v, want 580.159.03", version)
				}
				nvidiaProperties, _ := tt.properties.(*nvidia.GpuProperties)
				if nvidiaProperties != nil && nvidiaProperties.ComputeCapability != "" && props["compute-capability"] != "8.6" {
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

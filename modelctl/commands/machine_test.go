package commands

import (
	"reflect"
	"testing"

	"github.com/canonical/lscompute/pkg/machine"
	"github.com/canonical/lscompute/pkg/machine/device/pci/amd"
	"github.com/canonical/lscompute/pkg/machine/device/pci/intel"
	"github.com/canonical/lscompute/pkg/machine/device/pci/nvidia"
)

func Example_machineCommand_printMachineJson() {
	cmd := machineCommand{format: "json"}
	info, err := machineFixture("dummy-machine")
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
	info, err := machineFixture("dummy-machine")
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
			props: &intel.GpuProperties{Vram: new(uint64(8))},
			want:  &PciAdditionalDeviceProperties{Vram: new(uint64(8))},
		},
		{
			name:  "AMD",
			props: &amd.GpuProperties{Vram: new(uint64(8)), Microarchitecture: "gfx1032"},
			want:  &PciAdditionalDeviceProperties{Vram: new(uint64(8)), Microarchitecture: "gfx1032"},
		},
		{
			name: "NVIDIA",
			props: &nvidia.GpuProperties{
				Vram:              new(uint64(8)),
				ComputeCapability: "8.9",
				DriverVersion:     "580.95.05",
			},
			want: &PciAdditionalDeviceProperties{
				Vram:                new(uint64(8)),
				ComputeCapability:   "8.9",
				NvidiaDriverVersion: "580.95.05",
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

func Test_printMachine_unknownFormat(t *testing.T) {
	cmd := machineCommand{format: "xml"}
	info := &machine.Machine{}

	err := cmd.printMachine(*NewMachineDetails(info))
	if err == nil || err.Error() != `unknown format "xml"` {
		t.Errorf("expected error 'unknown format \"xml\"', got %v", err)
	}
}

package main

import (
	"bytes"
	"fmt"
	"os"
	"regexp"

	"github.com/foxboron/go-uefi/efi/attributes"
	"github.com/foxboron/go-uefi/efivar"
	"github.com/foxboron/go-uefi/efivarfs"
)

// From the UEFI spec:
// > The BootNext variable is a single UINT16 that defines the Boot#### 
// > option that is to be tried first on the next boot.
//
// go-uefi requires variable data implement efivar.Marshallable
type bootnext uint16

func (b bootnext) Marshal(buf *bytes.Buffer) {
	buf.Write(b.Bytes())
}

func (b bootnext) Bytes() []byte {
	// Serialize this as little endian.
	// From the UEFI spec:
	// > Supported processors are “little endian” machines
	// and
	// > All implementations designed to conform to this specification use “little endian” operation
	return []byte{byte(b & 0xff), byte((b & 0xff00) >> 8)}
}

func main() {
	efi := efivarfs.NewFS().Open();

	// go-uefi does not appear to have a way to iterate all boot entries, so
	// iterate the list the efivars directory for BootXXXX-{EFI GLOBAL VARIABLE UUID} files
	efi_global_re := regexp.QuoteMeta(attributes.EFI_GLOBAL_VARIABLE.Format());
	bootxxxx, err := regexp.Compile("^Boot[0-9A-Fa-f]{4}-" + efi_global_re);
	if err != nil {
		fmt.Printf("Regexp compile failed: %s\n", err);
		return;
	}

	// From the UEFI spec:
	// > The BootNext variable is a single UINT16 that defines the Boot#### 
	// > option that is to be tried first on the next boot.
	var next bootnext = 6 // later, this should be from user input that selects the boot id.
	err = efi.WriteVar(efivar.BootNext, next);

	if err != nil {
		fmt.Printf("Failed setting BootNext: %s\n", err);
		return;
	}

	entries, err := os.ReadDir(attributes.Efivars);
	if err != nil {
		fmt.Printf("Failed listing efivars path, %s: %s\n", attributes.Efivars, err);
		return;
	}

	for i, e := range entries {
		if bootxxxx.Match([]byte(e.Name())) {
			bootentry, err := efi.GetBootEntry(e.Name()[0:8])
			if err != nil {
				fmt.Printf("%d: %s -- failed to get boot entry: %s\n", i, e.Name(), err);
				continue;
			}
			fmt.Printf("%d: %s (%s)\n", i, e.Name()[0:8], bootentry.Description);
			if bootentry.Description == "Hurray" {
				for _, devicepath := range bootentry.FilePath {
					if devicepath != nil {
						fmt.Printf("  => %s\n", devicepath.Format());
					}
				}
			}
		}
	}
}

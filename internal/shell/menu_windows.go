package shell

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

const root = `Software\Classes`

type entry struct {
	key   string
	label string
	verb  string
}

var entries = []entry{
	{`*\shell\Zelock.Lock`, "Lock with Zelock", "--lock"},
	{`Directory\shell\Zelock.Lock`, "Lock with Zelock", "--lock"},
	{`SystemFileAssociations\.zelock\shell\Zelock.Unlock`, "Unlock with Zelock", "--unlock"},
	{`SystemFileAssociations\.zelock\shell\Zelock.Check`, "Check with Zelock", "--check"},
	{`SystemFileAssociations\.zelock\shell\Zelock.Salvage`, "Salvage with Zelock", "--salvage"},
}

// Install adds the per-user Explorer entries. No admin rights needed.
func Install() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.Abs(exe); err != nil {
		return err
	}
	low := strings.ToLower(exe)
	if strings.HasSuffix(low, "-dev.exe") || strings.Contains(low, `\appdata\local\temp\`) {
		return errors.New("install the menu from the built Zelock.exe, not from a dev build")
	}
	for _, e := range entries {
		if err := writeEntry(e, exe); err != nil {
			return err
		}
	}
	notifyShell()
	return nil
}

func writeEntry(e entry, exe string) error {
	base := root + `\` + e.key
	k, _, err := registry.CreateKey(registry.CURRENT_USER, base, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("cannot create %s: %w", e.key, err)
	}
	defer k.Close()
	if err := k.SetStringValue("", e.label); err != nil {
		return err
	}
	if err := k.SetStringValue("Icon", exe); err != nil {
		return err
	}
	// Player lets the verb show up for multi-selection; Explorer then invokes
	// it once per file and the single-instance lock feeds them all to one window.
	if err := k.SetStringValue("MultiSelectModel", "Player"); err != nil {
		return err
	}

	ck, _, err := registry.CreateKey(registry.CURRENT_USER, base+`\command`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer ck.Close()
	return ck.SetStringValue("", `"`+exe+`" `+e.verb+` "%1"`)
}

// Remove deletes the entries. Missing keys are not an error.
func Remove() error {
	var first error
	for _, e := range entries {
		base := root + `\` + e.key
		if err := registry.DeleteKey(registry.CURRENT_USER, base+`\command`); err != nil &&
			!errors.Is(err, registry.ErrNotExist) && first == nil {
			first = err
		}
		if err := registry.DeleteKey(registry.CURRENT_USER, base); err != nil &&
			!errors.Is(err, registry.ErrNotExist) && first == nil {
			first = err
		}
	}
	notifyShell()
	return first
}

func Installed() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, root+`\`+entries[0].key, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	k.Close()
	return true
}

// notifyShell tells Explorer the associations changed so the menu shows up
// without a logoff.
func notifyShell() {
	const (
		shcneAssocChanged = 0x08000000
		shcnfIDList       = 0x0000
	)
	p := syscall.NewLazyDLL("shell32.dll").NewProc("SHChangeNotify")
	p.Call(uintptr(shcneAssocChanged), uintptr(shcnfIDList), 0, 0)
}

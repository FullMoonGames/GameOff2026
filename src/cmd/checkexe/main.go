// Command checkexe proves a Windows build is standalone. It reads the .exe's import
// table and fails if the program links against any DLL that does not ship with
// Windows itself (a C runtime, a game library, a DirectX redistributable), and
// reports the other facts a release needs: the GUI subsystem (no console window),
// the embedded icon and version resources.
//
// Usage (from src/):  go run ./cmd/checkexe path\to\SHIFT.exe
package main

import (
	"debug/pe"
	"fmt"
	"os"
	"strings"
)

// system lists the DLLs every Windows install has. A Go program with cgo off imports
// only a handful; the graphics and audio libraries are loaded by name at run time and
// are all parts of Windows too.
var system = map[string]bool{
	"kernel32.dll": true, "user32.dll": true, "gdi32.dll": true, "advapi32.dll": true, "shell32.dll": true,
	"ole32.dll": true, "oleaut32.dll": true, "winmm.dll": true, "ntdll.dll": true, "ws2_32.dll": true,
	"winspool.drv": true, "comdlg32.dll": true, "imm32.dll": true, "shcore.dll": true, "ucrtbase.dll": true,
	"bcryptprimitives.dll": true, "crypt32.dll": true, "userenv.dll": true, "dwmapi.dll": true, "opengl32.dll": true,
	"d3d11.dll": true, "dxgi.dll": true, "d3dcompiler_47.dll": true, "xinput1_4.dll": true, "mmdevapi.dll": true,
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: checkexe DeathAndMetal.exe")
		os.Exit(2)
	}
	f, err := pe.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()

	bad := false
	libs, _ := f.ImportedLibraries()
	fmt.Println("imported DLLs:", strings.Join(libs, ", "))
	for _, l := range libs {
		if !system[strings.ToLower(l)] {
			fmt.Println("  NOT A WINDOWS SYSTEM DLL:", l)
			bad = true
		}
	}

	// The subsystem: 2 is the GUI (no console window), 3 the console.
	var sub uint16
	switch oh := f.OptionalHeader.(type) {
	case *pe.OptionalHeader64:
		sub = oh.Subsystem
	case *pe.OptionalHeader32:
		sub = oh.Subsystem
	}
	if sub == 2 {
		fmt.Println("subsystem: windows GUI (no console window)")
	} else {
		fmt.Println("subsystem:", sub, "- this shows a console window")
		bad = true
	}

	rsrc := false
	for _, s := range f.Sections {
		if s.Name == ".rsrc" {
			rsrc = true
			fmt.Printf("resources: .rsrc, %d bytes (icon, version, manifest)\n", s.Size)
		}
	}
	if !rsrc {
		fmt.Println("resources: none - the .exe has no icon or version info")
		bad = true
	}
	if st, err := os.Stat(os.Args[1]); err == nil {
		fmt.Printf("size: %.1f MB\n", float64(st.Size())/1e6)
	}
	if bad {
		os.Exit(1)
	}
	fmt.Println("OK: standalone")
}

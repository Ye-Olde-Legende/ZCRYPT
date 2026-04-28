// zcrypt.go — ZCRYPT 0.π.0426
// Batch encryption utility for offline backup storage
// Part of the Ye Olde Legende project
//
// Build:
//   Solaris/SPARC:  GOOS=solaris GOARCH=sparc64 go build -o zcrypt -ldflags "-s -w" zcrypt.go
//   Solaris/x86:    GOOS=solaris GOARCH=amd64   go build -o zcrypt -ldflags "-s -w" zcrypt.go
//   FreeBSD:        GOOS=freebsd GOARCH=amd64   go build -o zcrypt -ldflags "-s -w" zcrypt.go
//   Linux:          GOOS=linux   GOARCH=amd64   go build -o zcrypt -ldflags "-s -w" zcrypt.go
//   Windows:        GOOS=windows GOARCH=amd64   go build -o zcrypt.exe -ldflags "-s -w" zcrypt.go

package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const Version = "0.π.0426"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	if os.Args[1] != "help" && os.Args[1] != "-h" && os.Args[1] != "--help" {
		checkDependencies()
	}

	switch os.Args[1] {
	case "seal":
		cmdSeal(os.Args[2:])
	case "open":
		cmdOpen(os.Args[2:])
	case "verify":
		cmdVerify(os.Args[2:])
	case "help", "-h", "--help":
		printUsage()
	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Printf(`ZCRYPT %s — Ye Olde Legende

Usage:
  zcrypt seal <path> --recipient <key> [--sign <key>]
      Encrypt file or directory. Directories are packed with zpaqfranz first.
  zcrypt open <path> [--output <dir>]
      Decrypt .zcrypt file or directory. Automatically unpacks .zpaq archives.
  zcrypt verify <path>
      Verify all .zcrypt files in directory (decrypt to /dev/null).
`, Version)
}

// checkDependencies probes PATH for gpg and zpaqfranz (or zpaq)
// On Windows, .exe variants are also checked
func checkDependencies() {
	gpgOk := false
	for _, name := range gpgNames() {
		if _, err := exec.LookPath(name); err == nil {
			gpgOk = true
			break
		}
	}
	if !gpgOk {
		fmt.Fprintln(os.Stderr, "ERROR: gpg not found in PATH. Install GPG first.")
		os.Exit(1)
	}

	zpaqOk := false
	for _, name := range zpaqNames() {
		if _, err := exec.LookPath(name); err == nil {
			zpaqOk = true
			break
		}
	}
	if !zpaqOk {
		fmt.Fprintln(os.Stderr, "ERROR: zpaqfranz (or zpaq) not found in PATH. Install zpaqfranz first.")
		fmt.Fprintln(os.Stderr, "       https://github.com/fcorbelli/zpaqfranz")
		os.Exit(1)
	}

	fmt.Println("Dependencies OK: gpg, zpaqfranz")
}

// gpgNames returns possible GPG binary names for the current platform
func gpgNames() []string {
	names := []string{"gpg"}
	if runtime.GOOS == "windows" {
		names = append(names, "gpg.exe")
	}
	return names
}

// zpaqNames returns possible zpaq binary names for the current platform
func zpaqNames() []string {
	names := []string{"zpaqfranz", "zpaq"}
	if runtime.GOOS == "windows" {
		names = append(names, "zpaqfranz.exe", "zpaq.exe")
	}
	return names
}

// findZpaq locates the installed zpaq binary (zpaqfranz preferred)
func findZpaq() string {
	for _, name := range zpaqNames() {
		if _, err := exec.LookPath(name); err == nil {
			return name
		}
	}
	return "zpaqfranz"
}

// ============================================================
// SEAL
// ============================================================

// cmdSeal encrypts a file or directory
func cmdSeal(args []string) {
	var recipient, signKey string
	var target string

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--recipient", "-r":
			i++
			if i < len(args) {
				recipient = args[i]
			}
		case "--sign", "-s":
			i++
			if i < len(args) {
				signKey = args[i]
			}
		default:
			target = args[i]
		}
	}

	if target == "" || recipient == "" {
		fmt.Println("ERROR: --recipient is required")
		printUsage()
		os.Exit(1)
	}

	info, err := os.Stat(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}

	if info.IsDir() {
		sealDirectory(target, recipient, signKey)
	} else {
		sealFile(target, recipient, signKey)
	}
}

// sealDirectory packs a directory with zpaqfranz, then encrypts with GPG
func sealDirectory(dirPath, recipient, signKey string) {
	baseName := filepath.Base(dirPath)
	zpaqFile := baseName + ".tmp.zpaq"
	outputFile := baseName + ".zcrypt"
	zpaqCmd := findZpaq()

	fmt.Printf("Packing directory: %s -> %s\n", dirPath, zpaqFile)

	cmd := exec.Command(zpaqCmd, "a", zpaqFile, dirPath, "-all")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR packing directory: %v\n%s\n", err, stderr.String())
		os.Remove(zpaqFile)
		os.Exit(1)
	}

	fmt.Printf("Encrypting: %s -> %s\n", zpaqFile, outputFile)
	encryptFile(zpaqFile, outputFile, recipient, signKey)

	os.Remove(zpaqFile)
	fmt.Printf("Done: %s\n", outputFile)
}

// sealFile encrypts a single file
func sealFile(filePath, recipient, signKey string) {
	outputFile := filePath + ".zcrypt"
	encryptFile(filePath, outputFile, recipient, signKey)
}

// encryptFile runs GPG encryption on a single input file
func encryptFile(inputPath, outputPath, recipient, signKey string) {
	args := []string{
		"--encrypt",
		"--recipient", recipient,
		"--output", outputPath,
	}

	if signKey != "" {
		args = append(args, "--sign", "--local-user", signKey)
	}

	args = append(args, inputPath)

	cmd := exec.Command("gpg", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR encrypting %s: %v\n%s\n", inputPath, err, stderr.String())
		os.Remove(outputPath)
		os.Exit(1)
	}

	fmt.Printf("Encrypted: %s -> %s\n", inputPath, outputPath)
}

// ============================================================
// OPEN
// ============================================================

// cmdOpen decrypts a .zcrypt file or all .zcrypt files in a directory
// Zpaq archives are automatically unpacked after decryption
func cmdOpen(args []string) {
	var outputDir string
	var target string

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--output", "-o":
			i++
			if i < len(args) {
				outputDir = args[i]
			}
		default:
			target = args[i]
		}
	}

	if target == "" {
		fmt.Println("ERROR: no target specified")
		os.Exit(1)
	}

	info, err := os.Stat(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}

	if info.IsDir() {
		filepath.Walk(target, func(path string, fi os.FileInfo, err error) error {
			if err != nil || fi.IsDir() || !strings.HasSuffix(path, ".zcrypt") {
				return nil
			}
			decryptAndMaybeUnpack(path, outputDir)
			return nil
		})
	} else {
		decryptAndMaybeUnpack(target, outputDir)
	}
}

// decryptAndMaybeUnpack decrypts a .zcrypt file via GPG
//
// If the decrypted content is a zpaq archive, it is extracted into
// a directory named <filename>.d and the archive is removed
func decryptAndMaybeUnpack(path, outputDir string) {
	base := strings.TrimSuffix(filepath.Base(path), ".zcrypt")

	var output string
	if outputDir != "" {
		os.MkdirAll(outputDir, 0755)
		output = filepath.Join(outputDir, base)
	} else {
		output = filepath.Join(filepath.Dir(path), base)
	}

	cmd := exec.Command("gpg", "--decrypt", "--output", output, path)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR decrypting %s: %v\n%s\n", path, err, stderr.String())
		return
	}

	fmt.Printf("Decrypted: %s -> %s\n", path, output)

	if !isZpaqArchive(output) {
		return
	}

	extractDir := output + ".d"
	os.MkdirAll(extractDir, 0755)

	// zpaqfranz expects .zpaq extension — rename before extracting
	renamed := output + ".zpaq"
	if err := os.Rename(output, renamed); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR renaming %s -> %s: %v\n", output, renamed, err)
		return
	}
	output = renamed

	fmt.Printf("Unpacking archive: %s\n", output)

	zpaqCmd := findZpaq()
	extract := exec.Command(zpaqCmd, "x", output, "-to", extractDir, "-force")
	var extractStderr bytes.Buffer
	extract.Stderr = &extractStderr

	fmt.Printf("Running: %s x %s -to %s -force\n", zpaqCmd, output, extractDir)

	if err := extract.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR unpacking archive %s: %v\n%s\n", output, err, extractStderr.String())
		return
	}

	fmt.Printf("Unpacked: %s -> %s/\n", output, extractDir)

	os.Remove(output)
	fmt.Printf("Removed archive: %s\n", output)
}

// isZpaqArchive reads the first 4 bytes of the file and checks for
// the zpaq magic header: "zPQ" followed by any version byte
func isZpaqArchive(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()

	magic := make([]byte, 4)
	if _, err := f.Read(magic); err != nil {
		return false
	}

	// Classic zpaq: "zPQ" (0x7A 0x50 0x51)
	if magic[0] == 'z' && magic[1] == 'P' && magic[2] == 'Q' {
		return true
	}

	// zpaqfranz: "7kSt" (0x37 0x6B 0x53 0x74)
	if magic[0] == '7' && magic[1] == 'k' && magic[2] == 'S' && magic[3] == 't' {
		return true
	}

	return false
}

// ============================================================
// VERIFY
// ============================================================

// cmdVerify checks all .zcrypt files in a directory by decrypting to
// the null device. Success means the file is intact and the private
// key is available
func cmdVerify(args []string) {
	var target string

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--recipient", "-r":
			i++
		default:
			target = args[i]
		}
	}

	if target == "" {
		fmt.Println("ERROR: no target specified")
		os.Exit(1)
	}

	passed, failed := 0, 0

	filepath.Walk(target, func(path string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() || !strings.HasSuffix(path, ".zcrypt") {
			return nil
		}

		cmd := exec.Command("gpg", "--decrypt", "--output", os.DevNull, path)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr

		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "FAIL: %s\n", path)
			failed++
		} else {
			fmt.Printf("OK:   %s\n", path)
			passed++
		}
		return nil
	})

	fmt.Printf("\nVerified: %d passed, %d failed\n", passed, failed)
	if failed > 0 {
		os.Exit(1)
	}
}

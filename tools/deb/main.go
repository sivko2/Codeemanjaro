// Debian installer tool for Codeemanjaro. Increments the build counter,
// cross-compiles codee for Linux and packs it into a .deb package in the
// dist directory. It is written in pure Go, so packages can be made on any
// OS without dpkg. Run it from the project root with:
//
//	go run ./tools/deb [-arch amd64,arm64] [-maintainer "Name <email>"]
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/md5"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"codee/tools/internal/buildcounter"
)

// Name of the Debian package and of the installed executable.
const packageName = "codee"

// Source file that defines the MAJOR and MINOR version of the application.
const versionFile = "ide/version.go"

// Matches the MAJOR version constant in the version file.
var versionMajorRe = regexp.MustCompile(`(?m)^const versionMajor = (\d+)\s*$`)

// Matches the MINOR version constant in the version file.
var versionMinorRe = regexp.MustCompile(`(?m)^const versionMinor = (\d+)\s*$`)

// Directory the finished packages are written to.
const distDir = "dist"

// Path of the executable inside the package.
const binaryPath = "usr/bin/" + packageName

// Path of the copyright file inside the package.
const copyrightPath = "usr/share/doc/" + packageName + "/copyright"

// Short description shown by package managers.
const shortDescription = "Terminal-based IDE for C, C++ and Go"

// Long description shown by package managers, each line indented by one space.
const longDescription = " Codeemanjaro (codee) is a terminal-based development tool that helps\n" +
	" developers code, build and debug applications written in C, C++ and Go.\n"

// Content of the copyright file installed with the package.
const copyrightText = "Format: https://www.debian.org/doc/packaging-manuals/copyright-format/1.0/\n" +
	"Upstream-Name: Codeemanjaro\n"

// Target describes one Debian architecture and the Go settings that build for it.
type Target struct {
	// Debian architecture name.
	debArch string

	// Value of GOARCH used for the build.
	goArch string

	// Value of GOARM used for the build, empty if not needed.
	goArm string
}

// Supported Debian architectures keyed by their Debian name.
var targets = map[string]Target{
	"amd64": {debArch: "amd64", goArch: "amd64"},
	"arm64": {debArch: "arm64", goArch: "arm64"},
	"i386":  {debArch: "i386", goArch: "386"},
	"armhf": {debArch: "armhf", goArch: "arm", goArm: "7"},
}

// File describes one regular file placed into a package archive.
type File struct {
	// Path of the file inside the archive, without the leading "./".
	path string

	// Permission bits of the file.
	mode int64

	// Content of the file.
	data []byte
}

/* Entry point of the Debian installer tool. Parses flags, increments the
   build counter and creates one package per requested architecture.
 */
func main() {
	archList := flag.String("arch", "amd64", "comma-separated Debian architectures: amd64, arm64, i386, armhf")
	maintainer := flag.String("maintainer", "Codeemanjaro Maintainers <maintainer@example.com>", "package maintainer")
	flag.Parse()

	var selected []Target

	for _, name := range strings.Split(*archList, ",") {
		target, ok := targets[strings.TrimSpace(name)]

		if !ok {
			fail(fmt.Errorf("unsupported architecture %q", name))
		}

		selected = append(selected, target)
	}

	upstream, err := upstreamVersion()

	if err != nil {
		fail(err)
	}

	build, err := buildcounter.Next()

	if err != nil {
		fail(err)
	}

	version := fmt.Sprintf("%s-b%d", upstream, build)

	if err := os.MkdirAll(distDir, 0o755); err != nil {
		fail(err)
	}

	for _, target := range selected {
		output, err := makePackage(target, version, *maintainer)

		if err != nil {
			fail(err)
		}

		fmt.Printf("Created %s\n", output)
	}
}

/* Reads the MAJOR and MINOR version from the application sources, so that
   the package version always matches the version shown by the application.
   Returns:
   - string: the upstream version in the form MAJOR.MINOR
   - error: an error if the version file could not be read or parsed
 */
func upstreamVersion() (string, error) {
	data, err := os.ReadFile(versionFile)

	if err != nil {

		return "", err
	}

	major := versionMajorRe.FindSubmatch(data)
	minor := versionMinorRe.FindSubmatch(data)

	if major == nil || minor == nil {

		return "", fmt.Errorf("cannot find versionMajor and versionMinor in %s", versionFile)
	}

	return fmt.Sprintf("%s.%s", major[1], minor[1]), nil
}

/* Prints the error and exits the tool with a non-zero code.
   Parameters:
   - err: the error to report
 */
func fail(err error) {
	fmt.Fprintf(os.Stderr, "deb: %v\n", err)
	os.Exit(1)
}

/* Builds the executable for the target and writes the complete .deb package.
   Parameters:
   - target: the architecture to build for
   - version: the Debian package version
   - maintainer: the package maintainer
   Returns:
   - string: the path of the created package
   - error: an error if building or packing failed
 */
func makePackage(target Target, version, maintainer string) (string, error) {
	binary, err := buildBinary(target)

	if err != nil {

		return "", err
	}

	files := []File{
		{path: binaryPath, mode: 0o755, data: binary},
		{path: copyrightPath, mode: 0o644, data: []byte(copyrightText)},
	}

	control := controlFile(target, version, maintainer, files)
	controlFiles := []File{
		{path: "control", mode: 0o644, data: []byte(control)},
		{path: "md5sums", mode: 0o644, data: []byte(md5sums(files))},
	}

	now := time.Now()
	controlTar, err := tarGz(controlFiles, now)

	if err != nil {

		return "", err
	}

	dataTar, err := tarGz(files, now)

	if err != nil {

		return "", err
	}

	members := []File{
		{path: "debian-binary", mode: 0o644, data: []byte("2.0\n")},
		{path: "control.tar.gz", mode: 0o644, data: controlTar},
		{path: "data.tar.gz", mode: 0o644, data: dataTar},
	}

	output := filepath.Join(distDir, fmt.Sprintf("%s_%s_%s.deb", packageName, version, target.debArch))

	if err := os.WriteFile(output, arArchive(members, now), 0o644); err != nil {

		return "", err
	}

	return output, nil
}

/* Cross-compiles a static Linux executable for the target. The executable
   embeds the ide/BUILD_COUNTER file.
   Parameters:
   - target: the architecture to build for
   Returns:
   - []byte: the content of the built executable
   - error: an error if the build failed
 */
func buildBinary(target Target) ([]byte, error) {
	tmpDir, err := os.MkdirTemp("", "codee-deb-")

	if err != nil {

		return nil, err
	}

	defer os.RemoveAll(tmpDir)

	output := filepath.Join(tmpDir, packageName)
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w", "-o", output, ".")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=linux", "GOARCH="+target.goArch)

	if target.goArm != "" {
		cmd.Env = append(cmd.Env, "GOARM="+target.goArm)
	}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {

		return nil, fmt.Errorf("go build for %s failed: %v", target.debArch, err)
	}

	return os.ReadFile(output)
}

/* Creates the content of the Debian control file.
   Parameters:
   - target: the architecture of the package
   - version: the Debian package version
   - maintainer: the package maintainer
   - files: the files installed by the package, used for Installed-Size
   Returns:
   - string: the control file content
 */
func controlFile(target Target, version, maintainer string, files []File) string {
	size := 0

	for _, file := range files {
		size += len(file.data)
	}

	installedKiB := (size + 1023) / 1024
	var b strings.Builder
	fmt.Fprintf(&b, "Package: %s\n", packageName)
	fmt.Fprintf(&b, "Version: %s\n", version)
	fmt.Fprintf(&b, "Architecture: %s\n", target.debArch)
	fmt.Fprintf(&b, "Maintainer: %s\n", maintainer)
	fmt.Fprintf(&b, "Installed-Size: %d\n", installedKiB)
	fmt.Fprintf(&b, "Section: devel\n")
	fmt.Fprintf(&b, "Priority: optional\n")
	fmt.Fprintf(&b, "Description: %s\n%s", shortDescription, longDescription)

	return b.String()
}

/* Creates the content of the md5sums control file.
   Parameters:
   - files: the files installed by the package
   Returns:
   - string: one "checksum  path" line per file
 */
func md5sums(files []File) string {
	var b strings.Builder

	for _, file := range files {
		fmt.Fprintf(&b, "%x  %s\n", md5.Sum(file.data), file.path)
	}

	return b.String()
}

/* Creates a gzip-compressed tar archive with the given files and all their
   parent directories, owned by root.
   Parameters:
   - files: the files to put into the archive
   - modTime: the modification time of all entries
   Returns:
   - []byte: the compressed archive
   - error: an error if the archive could not be written
 */
func tarGz(files []File, modTime time.Time) ([]byte, error) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	written := map[string]bool{}

	for _, file := range files {
		dirs := strings.Split(file.path, "/")
		dirs = dirs[:len(dirs)-1]

		for i := range dirs {
			dir := strings.Join(dirs[:i+1], "/")

			if written[dir] {
				continue
			}

			written[dir] = true
			header := &tar.Header{Typeflag: tar.TypeDir, Name: "./" + dir + "/", Mode: 0o755, ModTime: modTime, Uname: "root", Gname: "root"}

			if err := tw.WriteHeader(header); err != nil {

				return nil, err
			}
		}

		header := &tar.Header{Typeflag: tar.TypeReg, Name: "./" + file.path, Mode: file.mode, Size: int64(len(file.data)), ModTime: modTime, Uname: "root", Gname: "root"}

		if err := tw.WriteHeader(header); err != nil {

			return nil, err
		}

		if _, err := tw.Write(file.data); err != nil {

			return nil, err
		}
	}

	if err := tw.Close(); err != nil {

		return nil, err
	}

	if err := gz.Close(); err != nil {

		return nil, err
	}

	return buf.Bytes(), nil
}

/* Creates a Unix ar archive, the outer container format of .deb packages.
   Parameters:
   - members: the archive members in their required order
   - modTime: the modification time of all members
   Returns:
   - []byte: the archive content
 */
func arArchive(members []File, modTime time.Time) []byte {
	var buf bytes.Buffer
	buf.WriteString("!<arch>\n")

	for _, member := range members {
		fmt.Fprintf(&buf, "%-16s%-12d%-6d%-6d%-8o%-10d`\n", member.path, modTime.Unix(), 0, 0, member.mode|0o100000, len(member.data))
		buf.Write(member.data)

		if len(member.data)%2 == 1 {
			buf.WriteByte('\n')
		}
	}

	return buf.Bytes()
}

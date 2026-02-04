package collector

import (
	"bufio"
	"bytes"
	"os/exec"
	"strings"
)

type Package struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Type    string `json:"type"` // deb, rpm, apk
}

// CollectPackages attempts to detect the package manager and return installed packages.
// It tries dpkg, then rpm, then apk.
func CollectPackages() ([]Package, error) {
	// Try dpkg (Debian/Ubuntu)
	if _, err := exec.LookPath("dpkg-query"); err == nil {
		return collectDpkg()
	}

	// Try rpm (RHEL/CentOS/Fedora)
	if _, err := exec.LookPath("rpm"); err == nil {
		return collectRpm()
	}

	// Try apk (Alpine)
	if _, err := exec.LookPath("apk"); err == nil {
		return collectApk()
	}

	return []Package{}, nil
}

func collectDpkg() ([]Package, error) {
	// dpkg-query -W -f='${Package},${Version}\n'
	cmd := exec.Command("dpkg-query", "-W", "-f=${Package},${Version}\n")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return parseOutput(output, "deb", ",")
}

func collectRpm() ([]Package, error) {
	// rpm -qa --queryformat '%{NAME},%{VERSION}\n'
	cmd := exec.Command("rpm", "-qa", "--queryformat", "%{NAME},%{VERSION}\n")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return parseOutput(output, "rpm", ",")
}

func collectApk() ([]Package, error) {
	// apk info -vv | sort
	// Output format for apk info -vv is "package-version - description". 
	// A better way might be 'apk info' to get names, then 'apk info -e -v'
	// Simplified: apk info -v prints "package-version". 
	// Let's use `apk list -I` if available, or just `apk info -v`.
	// parsing "package-version" is tricky if name contains dashes.
	// let's stick to simple `apk info` for now or omit complex parsing for MVP if mostly Ubuntu/RHEL.
	// Let's try `apk info -v` and strict parsing.
	
	cmd := exec.Command("apk", "info", "-v")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	
	var packages []Package
	scanner := bufio.NewScanner(bytes.NewReader(output))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		// Format: name-version
		// We'll find the last dash to split
		lastDash := strings.LastIndex(line, "-")
		if lastDash == -1 {
			packages = append(packages, Package{Name: line, Version: "unknown", Type: "apk"})
			continue
		}
		name := line[:lastDash]
		version := line[lastDash+1:]
		packages = append(packages, Package{Name: name, Version: version, Type: "apk"})
	}
	return packages, nil
}

func parseOutput(data []byte, pkgType string, separator string) ([]Package, error) {
	var packages []Package
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parts := strings.Split(line, separator)
		if len(parts) >= 2 {
			packages = append(packages, Package{
				Name:    parts[0],
				Version: parts[1],
				Type:    pkgType,
			})
		}
	}
	return packages, nil
}

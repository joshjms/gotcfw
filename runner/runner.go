package runner

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Compile compiles a C++ source file with -O2 and returns the path to the binary.
func Compile(src string) (string, error) {
	bin := strings.TrimSuffix(src, filepath.Ext(src))
	cmd := exec.Command("g++", "-O2", "-o", bin, src)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("compile %s: %w", src, err)
	}
	return bin, nil
}

// RunAll runs binary on every *.{inExt} file in inputDir,
// writing output to the same path with outExt.
func RunAll(binary, inputDir, inExt, outExt string) error {
	files, err := filepath.Glob(filepath.Join(inputDir, "*."+inExt))
	if err != nil {
		return err
	}
	for _, inFile := range files {
		outFile := strings.TrimSuffix(inFile, "."+inExt) + "." + outExt
		if err := runOne(binary, inFile, outFile); err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(inFile), err)
		}
	}
	return nil
}

func runOne(binary, inFile, outFile string) error {
	in, err := os.Open(inFile)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(outFile)
	if err != nil {
		return err
	}
	defer out.Close()

	cmd := exec.Command(binary)
	cmd.Stdin = in
	cmd.Stdout = out
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

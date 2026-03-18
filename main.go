package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 4 {
		printUsage()
		os.Exit(1)
	}

	filename := os.Args[1]
	findHexStr := os.Args[2]
	editHexStr := os.Args[3]

	// Parse Skip N (optional)
	skipN := 0
	var err error
	if len(os.Args) >= 5 {
		skipN, err = strconv.Atoi(os.Args[4])
		if err != nil {
			fmt.Printf("Error: Invalid number for 'skip': %v\n", err)
			os.Exit(1)
		}
	}

	// Parse Max Modify N (optional)
	maxModifyN := 0 // 0 means modify all
	if len(os.Args) >= 6 {
		maxModifyN, err = strconv.Atoi(os.Args[5])
		if err != nil {
			fmt.Printf("Error: Invalid number for 'max modify': %v\n", err)
			os.Exit(1)
		}
	}

	// Validation
	findBytes, err := hex.DecodeString(findHexStr)
	if err != nil {
		fmt.Printf("Error: Invalid hex string for 'find': %v\n", err)
		os.Exit(1)
	}

	editBytes, err := parseEditHex(editHexStr, findBytes)
	if err != nil {
		fmt.Printf("Error: Invalid hex string for 'edit': %v\n", err)
		os.Exit(1)
	}

	if len(findBytes) != len(editBytes) {
		fmt.Println("Error: 'find' and 'edit' hex strings must represent the same number of bytes (in-place patch).")
		os.Exit(1)
	}

	if len(findBytes) == 0 {
		fmt.Println("Error: Hex strings cannot be empty.")
		os.Exit(1)
	}

	// Perform Patching
	if err := patchFile(filename, findBytes, editBytes, skipN, maxModifyN); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}

func parseEditHex(editStr string, findBytes []byte) ([]byte, error) {
	if len(editStr)%2 != 0 {
		return nil, fmt.Errorf("odd length hex string")
	}
	
	// If lengths don't match, we can't infer wildcards correctly relative to findBytes
	// But the caller checks length equality later. We should check roughly here or just process.
	// Actually, we need them to match to pull from findBytes.
	expectedLen := len(findBytes)
	if len(editStr)/2 != expectedLen {
		return nil, fmt.Errorf("edit string length (%d chars) does not match find string length (%d chars)", len(editStr), len(findBytes)*2)
	}

	result := make([]byte, 0, expectedLen)
	
	for i := 0; i < expectedLen; i++ {
		sub := editStr[i*2 : i*2+2]
		if sub == "--" {
			result = append(result, findBytes[i])
		} else {
			// standard hex
			b, err := hex.DecodeString(sub)
			if err != nil {
				return nil, fmt.Errorf("invalid byte '%s' at index %d: %v", sub, i, err)
			}
			result = append(result, b[0])
		}
	}
	return result, nil
}

func patchFile(filename string, find []byte, edit []byte, skip int, max int) error {
	// Read entire file into memory (simple approach for a CLI tool)
	data, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	matches := 0
	modified := 0
	offset := 0
	
	// Create a buffer to construct the new file content (or modify in place if mutable)
	// Since slices share backing array, we can modify 'data' directly IF we are careful.
	// But 'bytes.Index' gives us relative offsets.
	
	// Better approach: Iterate and search
	for {
		// Find next match starting from current offset
		idx := bytes.Index(data[offset:], find)
		if idx == -1 {
			break // No more matches
		}

		// Absolute index in the file buffer
		absIdx := offset + idx
		
		matches++
		
		// Check if we should skip this match
		if matches <= skip {
			// Skip this match, move offset past it to avoid infinite loop on same find
			// Optimization: Should we move past the *whole* pattern or just 1 byte?
			// Usually search tools move past the pattern found to avoid overlapping replacements unless specified.
			// Given "patching", overlapping replacements are dangerous. We move past the pattern.
			offset = absIdx + len(find)
			continue
		}

		// Check if we hit the max modification limit (if max > 0)
		if max > 0 && modified >= max {
			break
		}

		// Apply the patch
		// We modify the slice in place
		copy(data[absIdx:], edit)
		modified++
		
		fmt.Printf("Patching match #%d at offset 0x%X\n", matches, absIdx)

		// Move offset
		offset = absIdx + len(find)
	}

	if modified == 0 {
		fmt.Println("No patches applied (either no matches found or all skipped).")
		return nil
	}

	// Write back to file
	// Permission 0644 is standard, but we should preserve original if possible. 
	// os.WriteFile creates or truncates.
	info, err := os.Stat(filename)
	perm := os.FileMode(0644)
	if err == nil {
		perm = info.Mode()
	}

	err = os.WriteFile(filename, data, perm)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	fmt.Printf("Success! %d matches found, %d skipped, %d patched.\n", matches, skip, modified)
	return nil
}

func printUsage() {
	fmt.Println("File Patcher 2.0 (Go Port)")
	fmt.Println("Usage: fp {filename} {find hex} {edit hex} {skip N} {max modify N}")
	fmt.Println("")
	fmt.Println("Arguments:")
	fmt.Println("  {filename}      Target file path")
	fmt.Println("  {find hex}      Hex pattern to find (e.g. FFFFFFFF)")
	fmt.Println("  {edit hex}      Hex pattern to replace with (Must be same length)")
	fmt.Println("  {skip N}        (Optional) Skip first N matches (default 0)")
	fmt.Println("  {max modify N}  (Optional) Max patches to apply (default 0 = all)")
	fmt.Println("")
	fmt.Println("Examples:")
	fmt.Println("  fp game.bin FFFFFFFF 00000000")
	fmt.Println("  fp game.bin FFFFFFFF 00000000 2")
	fmt.Println("  fp game.bin FFFFFFFF 00000000 3 1")
}

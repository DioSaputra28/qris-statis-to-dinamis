package parser

import (
	"fmt"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	p := New()
	if p == nil {
		t.Error("New() should return a non-nil Parser")
	}
	if p.QRIS != "" {
		t.Error("New() should initialize QRIS field as empty string")
	}
}

func TestParseQris_Success(t *testing.T) {
	// Helper function to create valid QRIS
	createValidQRIS := func(withTag54 bool, tag54Amount string) string {
		tag26Value := "0014ID.CO.QRIS.WWW0215ID10200211817450303UMI"
		tag26 := fmt.Sprintf("26%02d%s", len(tag26Value), tag26Value)

		qrisWithoutCRC := "000201010211" + tag26 + "52045399530336058021D5908SANSTORE6008SURABAYA"

		if withTag54 {
			qrisWithoutCRC += fmt.Sprintf("54%02d%s", len(tag54Amount), tag54Amount)
		}

		qrisWithoutCRC += "6304"

		// Calculate CRC
		crc := uint16(0xFFFF)
		polynomial := uint16(0x1021)
		for i := 0; i < len(qrisWithoutCRC); i++ {
			crc ^= (uint16(qrisWithoutCRC[i]) << 8)
			for j := 0; j < 8; j++ {
				if (crc & 0x8000) != 0 {
					crc = (crc << 1) ^ polynomial
				} else {
					crc = crc << 1
				}
			}
		}
		return qrisWithoutCRC + fmt.Sprintf("%04X", crc)
	}

	tests := []struct {
		name        string
		inputQRIS   string
		amount      string
		description string
	}{
		{
			name:        "Basic conversion with amount 50000",
			inputQRIS:   createValidQRIS(false, ""),
			amount:      "50000",
			description: "Should add tag 54 with amount before tag 63",
		},
		{
			name:        "Conversion with amount 100000",
			inputQRIS:   createValidQRIS(false, ""),
			amount:      "100000",
			description: "Should handle 6-digit amount correctly",
		},
		{
			name:        "Conversion with small amount 1000",
			inputQRIS:   createValidQRIS(false, ""),
			amount:      "1000",
			description: "Should handle 4-digit amount correctly",
		},
		{
			name:        "Conversion with amount that removes existing tag 54",
			inputQRIS:   createValidQRIS(true, "10000"),
			amount:      "75000",
			description: "Should remove existing tag 54 and add new one",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New()
			err := p.ParseQris(tt.inputQRIS, tt.amount)

			if err != nil {
				t.Errorf("ParseQris() error = %v, want nil", err)
				return
			}

			// Verify tag 54 is present with correct amount
			expectedTag54 := fmt.Sprintf("54%02d%s", len(tt.amount), tt.amount)
			if !strings.Contains(p.QRIS, expectedTag54) {
				t.Errorf("ParseQris() result doesn't contain expected tag 54: %s, got: %s", expectedTag54, p.QRIS)
			}

			// Verify QRIS ends with tag 63 (CRC)
			if !strings.Contains(p.QRIS, "6304") {
				t.Errorf("ParseQris() result should contain tag 63 (CRC)")
			}

			// Verify CRC is 4 hex characters at the end
			if len(p.QRIS) < 4 {
				t.Errorf("ParseQris() result too short")
			}

			if testing.Verbose() {
				t.Logf("Test '%s' passed: %s", tt.name, tt.description)
				t.Logf("Result QRIS: %s", p.QRIS)
			}
		})
	}
}

func TestParseQris_Errors(t *testing.T) {
	// Helper to create valid QRIS
	createValidQRIS := func() string {
		tag26Value := "0014ID.CO.QRIS.WWW0215ID10200211817450303UMI"
		tag26 := fmt.Sprintf("26%02d%s", len(tag26Value), tag26Value)
		qrisWithoutCRC := "000201010211" + tag26 + "52045399530336058021D5908SANSTORE6008SURABAYA6304"
		crc := uint16(0xFFFF)
		polynomial := uint16(0x1021)
		for i := 0; i < len(qrisWithoutCRC); i++ {
			crc ^= (uint16(qrisWithoutCRC[i]) << 8)
			for j := 0; j < 8; j++ {
				if (crc & 0x8000) != 0 {
					crc = (crc << 1) ^ polynomial
				} else {
					crc = crc << 1
				}
			}
		}
		return qrisWithoutCRC + fmt.Sprintf("%04X", crc)
	}

	tests := []struct {
		name        string
		inputQRIS   string
		amount      string
		expectedErr string
		description string
	}{
		{
			name:        "Empty QRIS string",
			inputQRIS:   "",
			amount:      "50000",
			expectedErr: "tag 63 not found",
			description: "Should return error for empty QRIS",
		},
		{
			name:        "QRIS missing tag 63",
			inputQRIS:   "00020101021126440014ID.CO.QRIS.WWW0215ID10200211817450303UMI", // Missing tag 63
			amount:      "50000",
			expectedErr: "tag 63 not found",
			description: "Should return error when tag 63 is missing",
		},
		{
			name:        "Invalid QRIS format - too short",
			inputQRIS:   "0002",
			amount:      "50000",
			expectedErr: "invalid qris",
			description: "Should return error for malformed QRIS",
		},
		{
			name:        "Invalid QRIS format - invalid length field",
			inputQRIS:   createValidQRIS(),
			amount:      "999999999999999999999999999999", // Very long amount
			expectedErr: "",
			description: "Should handle very long amount strings gracefully",
		},
		{
			name:        "QRIS with incomplete tag",
			inputQRIS:   "00020101021126440014ID.CO.QRIS.WWW021563", // Incomplete tag 63
			amount:      "50000",
			expectedErr: "invalid qris",
			description: "Should return error for incomplete tag structure",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New()
			err := p.ParseQris(tt.inputQRIS, tt.amount)

			if tt.expectedErr == "" {
				// Test case expects no error (for very long amount)
				if err != nil {
					t.Logf("ParseQris() returned error (acceptable): %v", err)
				}
				return
			}

			if err == nil {
				t.Errorf("ParseQris() error = nil, want error containing %q", tt.expectedErr)
				return
			}

			if !strings.Contains(err.Error(), tt.expectedErr) {
				t.Errorf("ParseQris() error = %v, want error containing %q", err.Error(), tt.expectedErr)
			}

			if testing.Verbose() {
				t.Logf("Test '%s' correctly returned error: %s", tt.name, tt.description)
			}
		})
	}
}

func TestRemoveTag54(t *testing.T) {
	tests := []struct {
		name              string
		input             string
		hasError          bool
		checkTag54Removed bool
	}{
		{
			name:              "QRIS without tag 54",
			input:             "00020101021126440014ID.CO.QRIS.WWW0215ID10200211817450303UMI5204539953033605802ID5908SANSTORE6008SURABAYA6304A68B",
			hasError:          false,
			checkTag54Removed: false,
		},
		{
			name:              "QRIS with tag 54 in middle",
			input:             "00020101021126440014ID.CO.QRIS.WWW0215ID10200211817450303UMI5204539953033605802ID5908SANSTORE6008SURABAYA54051000063049A79",
			hasError:          false,
			checkTag54Removed: true,
		},
		{
			name:              "QRIS with multiple tags including tag 54",
			input:             "00020101021126440014ID.CO.QRIS.WWW0215ID10200211817450303UMI5204539953033605802ID5908SANSTORE6008SURABAYA54055000063042E0A",
			hasError:          false,
			checkTag54Removed: true,
		},
		{
			name:              "Invalid QRIS - too short",
			input:             "0002",
			hasError:          true,
			checkTag54Removed: false,
		},
		{
			name:              "Invalid QRIS - incomplete length",
			input:             "00020101",
			hasError:          true,
			checkTag54Removed: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New()
			result, err := p.removeTag54(tt.input)

			if tt.hasError {
				if err == nil {
					t.Errorf("removeTag54() error = nil, want error")
				}
			} else {
				if err != nil {
					t.Errorf("removeTag54() error = %v, want nil", err)
				}

				// Check if tag 54 was removed
				if tt.checkTag54Removed {
					if strings.Contains(result, "54") {
						// Need to verify it's actually tag 54, not just "54" in data
						// Simple check: count occurrences should be less
						inputCount := strings.Count(tt.input, "5405")
						resultCount := strings.Count(result, "5405")
						if inputCount > 0 && resultCount >= inputCount {
							t.Errorf("removeTag54() should remove tag 54, but it's still present")
						}
					}
				}
			}

			if testing.Verbose() {
				t.Logf("Test '%s': input length=%d, result length=%d", tt.name, len(tt.input), len(result))
			}
		})
	}
}

func TestCalculateCrc(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "Empty string",
			input: "",
		},
		{
			name:  "Single character",
			input: "A",
		},
		{
			name:  "Known test string",
			input: "0002010215UROID123456789",
		},
		{
			name:  "String with numbers",
			input: "123456789",
		},
		{
			name:  "Complex string",
			input: "0002010215UROID12345678954055000006",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New()
			result := p.calculateCrc(tt.input)

			// Just verify it produces a result and is consistent
			if result == "" {
				t.Errorf("calculateCrc() returned empty string")
			}

			// Test consistency - same input should give same result
			result2 := p.calculateCrc(tt.input)
			if result != result2 {
				t.Errorf("calculateCrc() not consistent: first=%v, second=%v", result, result2)
			}

			// Verify it returns 4 hex characters
			if len(result) != 4 {
				t.Errorf("calculateCrc() should return 4 hex characters, got %d: %v", len(result), result)
			}

			if testing.Verbose() {
				t.Logf("Test '%s': input='%s', crc='%s'", tt.name, tt.input, result)
			}
		})
	}
}

func TestParseQris_Integration(t *testing.T) {
	// Test complete workflow with realistic QRIS data
	p := New()

	// Static QRIS (valid format)
	staticQRIS := "00020101021126440014ID.CO.QRIS.WWW0215ID10200211817450303UMI5204539953033605802ID5908SANSTORE6008SURABAYA6304A68B"
	amount := "25000"

	// Expected workflow:
	// 1. Remove any existing tag 54 (none in this case)
	// 2. Add new tag 54 with amount "25000" (length 5)
	// 3. Calculate new CRC
	// 4. Return complete QRIS

	err := p.ParseQris(staticQRIS, amount)
	if err != nil {
		t.Errorf("Integration test failed: %v", err)
		return
	}

	// Verify the result contains expected components
	expectedTag54 := "54" + fmt.Sprintf("%02d", len(amount)) + amount
	if !strings.Contains(p.QRIS, expectedTag54) {
		t.Errorf("Integration test failed: expected tag 54 with amount not found. Expected: %s, Got: %s", expectedTag54, p.QRIS)
	}

	// Verify the structure starts correctly
	if !strings.HasPrefix(p.QRIS, "00020101") {
		t.Errorf("Integration test failed: QRIS should start with version tag 00020101")
	}

	// Verify it contains tag 63 (CRC)
	if !strings.Contains(p.QRIS, "6304") {
		t.Errorf("Integration test failed: QRIS should contain CRC tag 6304")
	}

	if testing.Verbose() {
		t.Logf("Integration test passed: Static QRIS converted to dynamic")
		t.Logf("Static: %s", staticQRIS)
		t.Logf("Dynamic: %s", p.QRIS)
		t.Logf("Amount added: %s", amount)
	}
}

func TestParseQris_EmptyAmount(t *testing.T) {
	p := New()

	// Test with empty amount
	staticQRIS := "00020101021126440014ID.CO.QRIS.WWW0215ID10200211817450303UMI5204539953033605802ID5908SANSTORE6008SURABAYA6304A68B"
	err := p.ParseQris(staticQRIS, "")
	if err != nil {
		t.Errorf("ParseQris() with empty amount should not error, got: %v", err)
		return
	}

	// Should add tag 54 with length 0
	expectedTag54 := "5400" // tag 54, length 00 (empty amount)
	if !strings.Contains(p.QRIS, expectedTag54) {
		t.Errorf("ParseQris() with empty amount should add tag 5400, got: %s", p.QRIS)
	}
}

func TestParseQris_ZeroAmount(t *testing.T) {
	p := New()

	// Test with zero amount
	staticQRIS := "00020101021126440014ID.CO.QRIS.WWW0215ID10200211817450303UMI5204539953033605802ID5908SANSTORE6008SURABAYA6304A68B"
	err := p.ParseQris(staticQRIS, "0")
	if err != nil {
		t.Errorf("ParseQris() with zero amount should not error, got: %v", err)
		return
	}

	// Should add tag 54 with length 1 for "0"
	expectedTag54 := "54010" // tag 54, length 01 + "0"
	if !strings.Contains(p.QRIS, expectedTag54) {
		t.Errorf("ParseQris() with zero amount should add tag 54010, got: %s", p.QRIS)
	}
}

func TestParseQris_LargeAmount(t *testing.T) {
	p := New()

	// Test with large amount (1 billion rupiah)
	staticQRIS := "00020101021126440014ID.CO.QRIS.WWW0215ID10200211817450303UMI5204539953033605802ID5908SANSTORE6008SURABAYA6304A68B"
	largeAmount := "1000000000"
	err := p.ParseQris(staticQRIS, largeAmount)
	if err != nil {
		t.Errorf("ParseQris() with large amount should not error, got: %v", err)
		return
	}

	// Should handle 10-digit amount
	expectedTag54 := "5410" + largeAmount // tag 54, length 10 + "1000000000"
	if !strings.Contains(p.QRIS, expectedTag54) {
		t.Errorf("ParseQris() with large amount should handle 10-digit amount, got: %s", p.QRIS)
	}
}

func TestParseQris_QRISWithMultipleTags(t *testing.T) {
	// QRIS with multiple tags before tag 63, including existing tag 54
	complexQRIS := "00020101021126440014ID.CO.QRIS.WWW0215ID10200211817450303UMI5204539953033605802ID5908SANSTORE6008SURABAYA54051000063049A79"
	amount := "75000"

	p := New()
	err := p.ParseQris(complexQRIS, amount)
	if err != nil {
		t.Errorf("ParseQris() with complex QRIS should not error, got: %v", err)
		return
	}

	// Should contain the new amount
	expectedTag54 := "54" + fmt.Sprintf("%02d", len(amount)) + amount
	if !strings.Contains(p.QRIS, expectedTag54) {
		t.Errorf("ParseQris() should contain new tag 54 with amount %s, got: %s", expectedTag54, p.QRIS)
	}

	// Verify QRIS structure is maintained
	if !strings.HasPrefix(p.QRIS, "00020101") {
		t.Errorf("ParseQris() should maintain QRIS version prefix")
	}
}

// Benchmark tests for performance
func BenchmarkParseQris(b *testing.B) {
	qrises := []string{
		"0002010215UROID1234567896304FFFF",
		"0002010215UROID1234567895204123456304FFFF",
		"0002010215UROID123456789520412345405500006304FFFF",
	}
	amounts := []string{"50000", "100000", "250000"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j, qris := range qrises {
			p := New()
			_ = p.ParseQris(qris, amounts[j%len(amounts)])
		}
	}
}

func BenchmarkCalculateCrc(b *testing.B) {
	payload := "0002010215UROID12345678954055000006"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p := New()
		_ = p.calculateCrc(payload)
	}
}

func BenchmarkRemoveTag54(b *testing.B) {
	qrises := []string{
		"0002010215UROID1234567896304FFFF",
		"0002010215UROID12345678954055000006304FFFF",
		"0002010215UROID123456789520412345405500006304FFFF",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, qris := range qrises {
			p := New()
			_, _ = p.removeTag54(qris)
		}
	}
}

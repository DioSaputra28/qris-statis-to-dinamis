package parser

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Parser struct {
	QRIS string
}

func New() *Parser {
	return &Parser{}
}

// ParseQris converts a static QRIS to a dynamic QRIS by adding a transaction amount.
//
// This function performs several steps:
// 1. Removes the old tag 54 (Transaction Amount) from the static QRIS
// 2. Inserts a new tag 54 with the desired amount before tag 63 (CRC)
// 3. Recalculates the CRC-16 CCITT to ensure data integrity
// 4. Stores the resulting dynamic QRIS in the p.QRIS field
//
// Parameters:
//   - qris: Static QRIS string to be converted to dynamic
//   - amount: Transaction amount in string format (e.g., "10000", "50000")
//
// Returns:
//   - error: nil if successful, error if something goes wrong (invalid QRIS, tag 63 not found, etc.)
//
// Example:
//
//	parser := New()
//	err := parser.ParseQris("00020101021126...", "50000")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	dynamicQRIS := parser.QRIS
func (p *Parser) ParseQris(qris string, amount string) error {
	amountLength := len(amount)

	tag54 := fmt.Sprintf("54%02d%s", amountLength, amount)

	qris, err := p.removeTag54(qris)

	if err != nil {
		return err
	}

	tag63Position := strings.Index(qris, "6304")

	if tag63Position == -1 {
		return errors.New("tag 63 not found")
	}

	modifiedPayload := qris[:tag63Position] + tag54 + qris[tag63Position:]

	payloadWithoutCrc := modifiedPayload[:len(modifiedPayload)-4]

	newCrc := p.calculateCrc(payloadWithoutCrc)

	p.QRIS = fmt.Sprintf("%s%s", payloadWithoutCrc, newCrc)
	return nil
}

func (p *Parser) removeTag54(qris string) (string, error) {

	position := 0
	var result strings.Builder

	for position < len(qris) {
		if position+2 > len(qris) {
			return "", errors.New("invalid qris")
		}

		tag := qris[position : position+2]
		position += 2

		if position+2 > len(qris) {
			return "", errors.New("invalid qris")
		}

		length, err := strconv.Atoi(qris[position : position+2])
		if err != nil {
			return "", errors.New("invalid qris")
		}
		position += 2

		if position+length > len(qris) {
			return "", errors.New("invalid qris")
		}

		value := qris[position : position+length]
		position += length

		if tag != "54" {
			lengthString := fmt.Sprintf("%02d", length)
			result.WriteString(tag)
			result.WriteString(lengthString)
			result.WriteString(value)
		}
	}

	return result.String(), nil
}

func (p *Parser) calculateCrc(payload string) string {
	crc := uint16(0xFFFF)
	polynomial := uint16(0x1021)

	for i := 0; i < len(payload); i++ {
		crc ^= (uint16(payload[i]) << 8)

		for j := 0; j < 8; j++ {
			if (crc & 0x8000) != 0 {
				crc = (crc << 1) ^ polynomial
			} else {
				crc = crc << 1
			}
		}
	}

	return fmt.Sprintf("%04X", crc)
}

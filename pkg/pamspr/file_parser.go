package pamspr

import (
	"fmt"
	"strconv"
	"strings"
)

// FileParser handles parsing of file header and trailer records
type FileParser struct {
	validator *Validator
}

// NewFileParser creates a new file parser
func NewFileParser(validator *Validator) *FileParser {
	return &FileParser{
		validator: validator,
	}
}

// ParseFileHeader parses a file header record ("H ")
func (p *FileParser) ParseFileHeader(line string) (*FileHeader, error) {
	if len(line) != RecordLength {
		return nil, fmt.Errorf("invalid record length: expected %d, got %d", RecordLength, len(line))
	}

	fields := GetFieldDefinitions("H ")
	if fields == nil {
		return nil, fmt.Errorf("no field definitions for file header")
	}

	header := &FileHeader{
		RecordCode:               extractField(line, fields["RecordCode"]),
		InputSystem:              extractField(line, fields["InputSystem"]),
		StandardPaymentVersion:   extractField(line, fields["StandardPaymentVersion"]),
		IsRequestedForSameDayACH: extractField(line, fields["IsRequestedForSameDayACH"]),
	}

	// Validate header
	if p.validator != nil {
		if err := p.validator.ValidateFileHeader(header); err != nil {
			return nil, err
		}
	}

	return header, nil
}

// ParseFileTrailer parses a file trailer record ("E ")
func (p *FileParser) ParseFileTrailer(line string) (*FileTrailer, error) {
	if len(line) != RecordLength {
		return nil, fmt.Errorf("invalid record length: expected %d, got %d", RecordLength, len(line))
	}

	fields := GetFieldDefinitions("E ")
	if fields == nil {
		return nil, fmt.Errorf("no field definitions for file trailer")
	}

	records, err := parseNumericField(line, fields["TotalCountRecords"], "TotalCountRecords")
	if err != nil {
		return nil, err
	}
	payments, err := parseNumericField(line, fields["TotalCountPayments"], "TotalCountPayments")
	if err != nil {
		return nil, err
	}
	amount, err := parseNumericField(line, fields["TotalAmountPayments"], "TotalAmountPayments")
	if err != nil {
		return nil, err
	}

	trailer := &FileTrailer{
		RecordCode:          extractField(line, fields["RecordCode"]),
		TotalCountRecords:   records,
		TotalCountPayments:  payments,
		TotalAmountPayments: amount,
	}

	return trailer, nil
}

// Helper functions
func extractField(line string, field FieldDefinition) string {
	value, err := SecureExtractField(line, field, "field", DefaultSecurityConfig())
	if err != nil {
		// TODO: Add proper error handling/logging
		return ""
	}
	return value
}

func extractFieldTrimmed(line string, field FieldDefinition) string {
	value, err := SecureExtractFieldTrimmed(line, field, "field", DefaultSecurityConfig())
	if err != nil {
		// TODO: Add proper error handling/logging
		return ""
	}
	return value
}

// parseAmount converts a numeric field to an int64.
// A blank field is 0. A field that is not numeric is an error.
func parseAmount(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("invalid numeric value %q", s)
		}
	}
	amount, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid numeric value %q: %w", s, err)
	}
	return amount, nil
}

// parseNumericField parses a numeric field and names the field in the error.
func parseNumericField(line string, field FieldDefinition, name string) (int64, error) {
	value, err := parseAmount(extractField(line, field))
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return value, nil
}

package pamspr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidationError(t *testing.T) {
	err := ValidationError{
		Field:   "Amount",
		Value:   "-100",
		Rule:    "positive",
		Message: "amount cannot be negative",
	}

	expected := "validation error: field=Amount, value=-100, rule=positive, message=amount cannot be negative"
	if err.Error() != expected {
		t.Errorf("Expected error message '%s', got '%s'", expected, err.Error())
	}
}

func TestValidateFileHeader(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		header    *FileHeader
		expectErr bool
		errField  string
	}{
		{
			name: "Valid header",
			header: &FileHeader{
				RecordCode:               "H ",
				InputSystem:              "TEST_SYSTEM",
				StandardPaymentVersion:   "502",
				IsRequestedForSameDayACH: "0",
			},
			expectErr: false,
		},
		{
			name: "Invalid record code",
			header: &FileHeader{
				RecordCode:             "XX",
				StandardPaymentVersion: "502",
			},
			expectErr: true,
			errField:  "RecordCode",
		},
		{
			name: "Invalid version",
			header: &FileHeader{
				RecordCode:             "H ",
				StandardPaymentVersion: "500",
			},
			expectErr: true,
			errField:  "StandardPaymentVersion",
		},
		{
			name: "Invalid SDA flag",
			header: &FileHeader{
				RecordCode:               "H ",
				StandardPaymentVersion:   "502",
				IsRequestedForSameDayACH: "X",
			},
			expectErr: true,
			errField:  "IsRequestedForSameDayACH",
		},
		{
			name: "Blank SDA flag is valid",
			header: &FileHeader{
				RecordCode:               "H ",
				StandardPaymentVersion:   "502",
				IsRequestedForSameDayACH: "",
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateFileHeader(tt.header)
			if tt.expectErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
			if tt.expectErr && err != nil {
				if valErr, ok := err.(ValidationError); ok {
					if valErr.Field != tt.errField {
						t.Errorf("Expected error on field %s, got %s", tt.errField, valErr.Field)
					}
				}
			}
		})
	}
}

func TestValidateACHPayment(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		payment   *ACHPayment
		expectErr bool
		errField  string
	}{
		{
			name: "Valid ACH payment",
			payment: &ACHPayment{
				Amount:                       100000,
				PayeeName:                    "JOHN DOE",
				RoutingNumber:                "021000021",
				AccountNumber:                "1234567890",
				ACH_TransactionCode:          "22",
				PaymentID:                    "PAY001",
				TIN:                          "123456789",
				PaymentRecipientTINIndicator: "1",
			},
			expectErr: false,
		},
		{
			name: "Negative amount",
			payment: &ACHPayment{
				Amount:              -100,
				PayeeName:           "JOHN DOE",
				RoutingNumber:       "021000021",
				AccountNumber:       "1234567890",
				ACH_TransactionCode: "22",
				PaymentID:           "PAY001",
			},
			expectErr: true,
			errField:  "Amount",
		},
		{
			name: "Missing payee name",
			payment: &ACHPayment{
				Amount:              100000,
				PayeeName:           "",
				RoutingNumber:       "021000021",
				AccountNumber:       "1234567890",
				ACH_TransactionCode: "22",
				PaymentID:           "PAY001",
			},
			expectErr: true,
			errField:  "PayeeName",
		},
		{
			name: "Invalid routing number",
			payment: &ACHPayment{
				Amount:              100000,
				PayeeName:           "JOHN DOE",
				RoutingNumber:       "123456789", // Invalid checksum
				AccountNumber:       "1234567890",
				ACH_TransactionCode: "22",
				PaymentID:           "PAY001",
			},
			expectErr: true,
			errField:  "RoutingNumber",
		},
		{
			name: "All zeros account number",
			payment: &ACHPayment{
				Amount:              100000,
				PayeeName:           "JOHN DOE",
				RoutingNumber:       "021000021",
				AccountNumber:       "00000000000000000",
				ACH_TransactionCode: "22",
				PaymentID:           "PAY001",
			},
			expectErr: true,
			errField:  "AccountNumber",
		},
		{
			name: "Invalid transaction code",
			payment: &ACHPayment{
				Amount:              100000,
				PayeeName:           "JOHN DOE",
				RoutingNumber:       "021000021",
				AccountNumber:       "1234567890",
				ACH_TransactionCode: "99",
				PaymentID:           "PAY001",
			},
			expectErr: true,
			errField:  "ACH_TransactionCode",
		},
		{
			name: "Invalid TIN",
			payment: &ACHPayment{
				Amount:              100000,
				PayeeName:           "JOHN DOE",
				RoutingNumber:       "021000021",
				AccountNumber:       "1234567890",
				ACH_TransactionCode: "22",
				PaymentID:           "PAY001",
				TIN:                 "12345", // Too short
			},
			expectErr: true,
			errField:  "TIN",
		},
		{
			name: "Missing payment ID",
			payment: &ACHPayment{
				Amount:              100000,
				PayeeName:           "JOHN DOE",
				RoutingNumber:       "021000021",
				AccountNumber:       "1234567890",
				ACH_TransactionCode: "22",
				PaymentID:           "",
			},
			expectErr: true,
			errField:  "PaymentID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateACHPayment(tt.payment)
			if tt.expectErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
			if tt.expectErr && err != nil {
				if valErr, ok := err.(ValidationError); ok {
					if valErr.Field != tt.errField {
						t.Errorf("Expected error on field %s, got %s", tt.errField, valErr.Field)
					}
				}
			}
		})
	}
}

func TestValidateIATPayment(t *testing.T) {
	validator := NewValidator()

	payment := &ACHPayment{
		Amount:                 100000,
		PayeeName:              "JOHN DOE",
		RoutingNumber:          "021000021",
		AccountNumber:          "1234567890",
		ACH_TransactionCode:    "22",
		PaymentID:              "PAY001",
		StandardEntryClassCode: "IAT",
		// Missing required IAT fields
	}

	err := validator.ValidateACHPayment(payment)
	if err == nil {
		t.Error("Expected error for IAT payment missing required fields")
	}

	// Add required fields
	payment.PayeeAddressLine1 = "123 MAIN ST"
	payment.CityName = "LONDON"
	payment.CountryCodeText = "GB"

	err = validator.ValidateACHPayment(payment)
	if err != nil {
		t.Errorf("Unexpected error for valid IAT payment: %v", err)
	}
}

func TestValidateCheckPayment(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		payment   *CheckPayment
		expectErr bool
		errField  string
	}{
		{
			name: "Valid check payment",
			payment: &CheckPayment{
				Amount:    100000,
				PayeeName: "ABC COMPANY",
				PaymentID: "CHK001",
				TIN:       "123456789",
			},
			expectErr: false,
		},
		{
			name: "Zero amount check",
			payment: &CheckPayment{
				Amount:    0,
				PayeeName: "ABC COMPANY",
				PaymentID: "CHK001",
			},
			expectErr: true,
			errField:  "Amount",
		},
		{
			name: "Negative amount check",
			payment: &CheckPayment{
				Amount:    -100,
				PayeeName: "ABC COMPANY",
				PaymentID: "CHK001",
			},
			expectErr: true,
			errField:  "Amount",
		},
		{
			name: "Missing payee name",
			payment: &CheckPayment{
				Amount:    100000,
				PayeeName: "",
				PaymentID: "CHK001",
			},
			expectErr: true,
			errField:  "PayeeName",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateCheckPayment(tt.payment)
			if tt.expectErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
			if tt.expectErr && err != nil {
				if valErr, ok := err.(ValidationError); ok {
					if valErr.Field != tt.errField {
						t.Errorf("Expected error on field %s, got %s", tt.errField, valErr.Field)
					}
				}
			}
		})
	}
}

func TestValidateRoutingNumber(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		rtn       string
		expectErr bool
	}{
		{"Valid routing number", "021000021", false},
		{"Valid routing number 2", "011401533", false},
		{"Too short", "12345678", true},
		{"Too long", "1234567890", true},
		{"Non-numeric", "12345678X", true},
		{"Invalid prefix", "991234567", true},
		{"Invalid checksum", "123456789", true},
		{"Valid prefix 00", "001234561", false}, // Government
		{"Valid prefix 12", "121234564", false},
		{"Valid prefix 21", "211234568", false}, // Thrift
		{"Valid prefix 32", "321234568", false},
		{"Valid prefix 61", "611234566", false}, // Electronic
		{"Valid prefix 72", "721234566", false},
		{"Valid prefix 80", "801234567", false}, // Traveler's checks
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.validateRoutingNumber(tt.rtn)
			if tt.expectErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestValidateSameDayACH(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		file      *File
		expectErr bool
	}{
		{
			name: "Not SDA file",
			file: &File{
				Header: &FileHeader{
					IsRequestedForSameDayACH: "0",
				},
			},
			expectErr: false,
		},
		{
			name: "Valid SDA file",
			file: &File{
				Header: &FileHeader{
					IsRequestedForSameDayACH: "1",
				},
				Schedules: []Schedule{
					&ACHSchedule{
						Header: &ACHScheduleHeader{
							StandardEntryClassCode: "PPD",
						},
						BaseSchedule: BaseSchedule{
							Payments: []Payment{
								&ACHPayment{Amount: 50000}, // $500
							},
						},
					},
				},
			},
			expectErr: false,
		},
		{
			name: "SDA with check schedule",
			file: &File{
				Header: &FileHeader{
					IsRequestedForSameDayACH: "1",
				},
				Schedules: []Schedule{
					&CheckSchedule{},
				},
			},
			expectErr: true,
		},
		{
			name: "SDA with amount over limit",
			file: &File{
				Header: &FileHeader{
					IsRequestedForSameDayACH: "1",
				},
				Schedules: []Schedule{
					&ACHSchedule{
						Header: &ACHScheduleHeader{
							StandardEntryClassCode: "PPD",
						},
						BaseSchedule: BaseSchedule{
							Payments: []Payment{
								&ACHPayment{Amount: 200000000}, // $2,000,000
							},
						},
					},
				},
			},
			expectErr: true,
		},
		{
			name: "SDA with IAT",
			file: &File{
				Header: &FileHeader{
					IsRequestedForSameDayACH: "1",
				},
				Schedules: []Schedule{
					&ACHSchedule{
						Header: &ACHScheduleHeader{
							StandardEntryClassCode: "IAT",
						},
						BaseSchedule: BaseSchedule{
							Payments: []Payment{},
						},
					},
				},
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateSameDayACH(tt.file)
			if tt.expectErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestValidateBalancing(t *testing.T) {
	validator := NewValidator()

	// Create a properly balanced file
	file := &File{
		Header: &FileHeader{},
		Schedules: []Schedule{
			&ACHSchedule{
				Header: &ACHScheduleHeader{},
				BaseSchedule: BaseSchedule{
					Payments: []Payment{
						&ACHPayment{Amount: 100000},
						&ACHPayment{Amount: 200000},
					},
					Trailer: &ScheduleTrailer{
						ScheduleCount:  2,
						ScheduleAmount: 300000,
					},
				},
			},
		},
		Trailer: &FileTrailer{
			TotalCountRecords:   6, // Header + Schedule Header + 2 Payments + Schedule Trailer + Trailer
			TotalCountPayments:  2,
			TotalAmountPayments: 300000,
		},
	}

	err := validator.ValidateBalancing(file)
	if err != nil {
		t.Errorf("Unexpected error for balanced file: %v", err)
	}

	// Test unbalanced payment count
	file.Trailer.TotalCountPayments = 3
	err = validator.ValidateBalancing(file)
	if err == nil {
		t.Error("Expected error for unbalanced payment count")
	}

	// Test unbalanced amount
	file.Trailer.TotalCountPayments = 2
	file.Trailer.TotalAmountPayments = 400000
	err = validator.ValidateBalancing(file)
	if err == nil {
		t.Error("Expected error for unbalanced amount")
	}

	// Test unbalanced record count
	file.Trailer.TotalAmountPayments = 300000
	file.Trailer.TotalCountRecords = 10
	err = validator.ValidateBalancing(file)
	if err == nil {
		t.Error("Expected error for unbalanced record count")
	}
}

func TestValidateCTXAddendum(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		payment   *ACHPayment
		expectErr bool
	}{
		{
			name: "Non-CTX payment",
			payment: &ACHPayment{
				StandardEntryClassCode: "PPD",
			},
			expectErr: false,
		},
		{
			name: "CTX without addendum",
			payment: &ACHPayment{
				StandardEntryClassCode: "CTX",
				Addenda:                []*ACHAddendum{},
			},
			expectErr: true,
		},
		{
			name: "CTX with valid addendum",
			payment: &ACHPayment{
				StandardEntryClassCode: "CTX",
				Addenda: []*ACHAddendum{
					{
						RecordCode:         "04",
						AddendaInformation: "ISA*00*          *00*          ",
					},
				},
			},
			expectErr: false,
		},
		{
			name: "CTX with wrong record code",
			payment: &ACHPayment{
				StandardEntryClassCode: "CTX",
				Addenda: []*ACHAddendum{
					{
						RecordCode:         "03",
						AddendaInformation: "ISA*00*          *00*          ",
					},
				},
			},
			expectErr: true,
		},
		{
			name: "CTX without ISA",
			payment: &ACHPayment{
				StandardEntryClassCode: "CTX",
				Addenda: []*ACHAddendum{
					{
						RecordCode:         "04",
						AddendaInformation: "BPR*00*          *00*          ",
					},
				},
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateCTXAddendum(tt.payment)
			if tt.expectErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestValidateHexCharacters(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		data      string
		expectErr bool
	}{
		{"Valid ASCII", "HELLO@WORLD@ABC", false},
		{"Valid special chars", "TEST@^_{}|~", false},
		{"Invalid hex 0x00", "TEST\x00DATA", true},
		{"Invalid hex 0x1F", "TEST\x1FDATA", true},
		{"Invalid hex 0x3F", "TEST\x3FDATA", true},
		{"Valid hex 0x40", "TEST@DATA", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateHexCharacters(tt.data)
			if tt.expectErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestValidateScheduleNumber(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		schedNum  string
		expectErr bool
	}{
		{"Valid alphanumeric", "TEST001", false},
		{"Valid with dash", "TEST-001", false},
		{"All uppercase", "SCHEDULE1", false},
		{"Lowercase converted", "test001", false}, // Should be converted to uppercase
		{"With spaces", "  TEST001  ", false},     // Should be trimmed
		{"Empty string", "", true},
		{"Invalid chars", "TEST@001", true},
		{"Invalid chars 2", "TEST.001", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateScheduleNumber(tt.schedNum)
			if tt.expectErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestValidateAgencySpecific(t *testing.T) {
	validator := NewValidator()

	// Test IRS validation
	irsPayment := &ACHPayment{
		Reconcilement: strings.Repeat("X", 100), // Correct length
	}
	err := validator.ValidateAgencySpecific(irsPayment, "IRS")
	if err != nil {
		t.Errorf("Unexpected error for valid IRS payment: %v", err)
	}

	// Test IRS with wrong length
	irsPayment.Reconcilement = "TOO SHORT"
	err = validator.ValidateAgencySpecific(irsPayment, "IRS")
	if err == nil {
		t.Error("Expected error for invalid IRS reconcilement length")
	}

	// Test VA with valid reconcilement
	validVAPayment := &ACHPayment{
		Reconcilement: "01" + "02" + "A" + "B" + "CD" + "EF" + "123456789012" + strings.Repeat(" ", 78),
	}
	err = validator.ValidateAgencySpecific(validVAPayment, "VA")
	if err != nil {
		t.Errorf("Unexpected error for VA: %v", err)
	}

	// Test SSA with valid reconcilement
	validSSAPayment := &ACHPayment{
		Reconcilement: "1" + "AB" + "C" + strings.Repeat(" ", 96),
	}
	err = validator.ValidateAgencySpecific(validSSAPayment, "SSA")
	if err != nil {
		t.Errorf("Unexpected error for SSA: %v", err)
	}

	err = validator.ValidateAgencySpecific(&ACHPayment{}, "UNKNOWN")
	if err != nil {
		t.Errorf("Unexpected error for unknown agency: %v", err)
	}
}

func TestValidateFileStructure(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		file      *File
		expectErr bool
	}{
		{
			name: "Valid file structure",
			file: &File{
				Header: &FileHeader{},
				Schedules: []Schedule{
					&ACHSchedule{
						BaseSchedule: BaseSchedule{
							Payments: []Payment{
								&ACHPayment{RoutingNumber: "021000021"},
								&ACHPayment{RoutingNumber: "021000021"},
							},
						},
					},
				},
				Trailer: &FileTrailer{},
			},
			expectErr: false,
		},
		{
			name: "Missing header",
			file: &File{
				Schedules: []Schedule{},
				Trailer:   &FileTrailer{},
			},
			expectErr: true,
		},
		{
			name: "Missing trailer",
			file: &File{
				Header:    &FileHeader{},
				Schedules: []Schedule{},
			},
			expectErr: true,
		},
		{
			name: "Mixed payment types in ACH schedule",
			file: &File{
				Header: &FileHeader{},
				Schedules: []Schedule{
					&ACHSchedule{
						BaseSchedule: BaseSchedule{
							Payments: []Payment{
								&ACHPayment{},
								&CheckPayment{}, // Wrong type
							},
						},
					},
				},
				Trailer: &FileTrailer{},
			},
			expectErr: true,
		},
		{
			name: "ACH payments out of routing number order",
			file: &File{
				Header: &FileHeader{},
				Schedules: []Schedule{
					&ACHSchedule{
						BaseSchedule: BaseSchedule{
							Payments: []Payment{
								&ACHPayment{RoutingNumber: "121000248"},
								&ACHPayment{RoutingNumber: "021000021"}, // Lower RTN after higher
							},
						},
					},
				},
				Trailer: &FileTrailer{},
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateFileStructure(tt.file)
			if tt.expectErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestACHPaymentValidateRejectsBadRouting(t *testing.T) {
	payment := &ACHPayment{
		Amount:        100000,
		PayeeName:     "JOHN DOE",
		PaymentID:     "PAY001",
		RoutingNumber: "123456789",
	}
	if err := payment.Validate(); err == nil {
		t.Fatal("expected routing number 123456789 to fail ACHPayment.Validate")
	}
}

func TestValidateFileStructure_RequiresSchedulesAndPayments(t *testing.T) {
	v := NewValidator()

	noSchedules, err := NewFileBuilder().WithHeader("TEST SYSTEM", "502", false).Build()
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if err := v.ValidateFileStructure(noSchedules); err == nil {
		t.Error("ValidateFileStructure() error = nil, want an error for a file with no schedules")
	}

	emptyThenFull, err := NewFileBuilder().
		WithHeader("TEST SYSTEM", "502", false).
		StartACHSchedule("000000000001", "Vendor", "12345678", "PPD").
		StartACHSchedule("000000000002", "Vendor", "12345678", "PPD").
		AddACHPayment(&ACHPayment{Amount: 100, PayeeName: "JOHN DOE", PaymentID: "PAY001"}).
		Build()
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if err := v.ValidateFileStructure(emptyThenFull); err == nil {
		t.Error("ValidateFileStructure() error = nil, want an error for a schedule with no payments")
	}

	full, err := NewFileBuilder().
		WithHeader("TEST SYSTEM", "502", false).
		StartACHSchedule("000000000001", "Vendor", "12345678", "PPD").
		AddACHPayment(&ACHPayment{Amount: 100, PayeeName: "JOHN DOE", PaymentID: "PAY001"}).
		Build()
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if err := v.ValidateFileStructure(full); err != nil {
		t.Errorf("ValidateFileStructure() error = %v, want nil", err)
	}
}

func TestValidateACHPaymentAllZeroAccountNumber(t *testing.T) {
	for _, tt := range []struct {
		name    string
		account string
		wantErr bool
	}{
		{name: "blank", account: "                 ", wantErr: true},
		{name: "all zeros", account: "00000000000000000", wantErr: true},
		{name: "zeros with trailing spaces", account: "0000000000       ", wantErr: true},
		{name: "zeros with leading spaces", account: "       0000000000", wantErr: true},
		{name: "nonzero with padding", account: "0000000001       ", wantErr: false},
		{name: "nonzero", account: "1234567890", wantErr: false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			payment := &ACHPayment{
				Amount:              1000,
				PayeeName:           "JOHN DOE",
				RoutingNumber:       "021000021",
				AccountNumber:       tt.account,
				ACH_TransactionCode: "22",
				PaymentID:           "PAY001",
			}
			err := NewValidator().ValidateACHPayment(payment)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ValidateACHPayment() error = nil, want an error for account %q", tt.account)
				}
				if !strings.Contains(err.Error(), "account number cannot be blank or all zeros") {
					t.Errorf("ValidateACHPayment() error = %v, want an account number error", err)
				}
			} else if err != nil {
				t.Errorf("ValidateACHPayment() error = %v, want nil", err)
			}
		})
	}
}

func TestValidateSyntheticValidFiles(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "testdata", "synthetic", "valid", "*.spr"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no synthetic valid files found: %v", err)
	}
	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			file, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()

			f, err := NewReader(file).Read()
			if err != nil {
				t.Fatalf("Read() error = %v", err)
			}
			v := NewValidator()
			for _, check := range []struct {
				name string
				fn   func(*File) error
			}{
				{name: "structure", fn: v.ValidateFileStructure},
				{name: "balancing", fn: v.ValidateBalancing},
				{name: "same day ACH", fn: v.ValidateSameDayACH},
			} {
				if err := check.fn(f); err != nil {
					t.Errorf("%s validation failed: %v", check.name, err)
				}
			}
			if err := v.ValidateFileHeader(f.Header); err != nil {
				t.Errorf("header validation failed: %v", err)
			}
			for i, schedule := range f.Schedules {
				for j, payment := range schedule.GetPayments() {
					var err error
					switch p := payment.(type) {
					case *ACHPayment:
						err = v.ValidateACHPayment(p)
					case *CheckPayment:
						err = v.ValidateCheckPayment(p)
					default:
						t.Errorf("unexpected payment type %T", payment)
					}
					if err != nil {
						t.Errorf("schedule %d, payment %d: %v", i+1, j+1, err)
					}
				}
			}
		})
	}
}

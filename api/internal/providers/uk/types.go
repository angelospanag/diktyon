package uk

import "strings"

// SearchResponse is returned by GET /search/companies
type SearchResponse struct {
	Items        []SearchItem `json:"items"`
	TotalResults int          `json:"total_results"`
}

type SearchItem struct {
	CompanyNumber  string `json:"company_number"`
	Title          string `json:"title"`
	CompanyStatus  string `json:"company_status"`
	CompanyType    string `json:"company_type"`
	AddressSnippet string `json:"address_snippet"`
	DateOfCreation string `json:"date_of_creation"`
}

// CompanyProfile is returned by GET /company/{company_number}
type CompanyProfile struct {
	CompanyNumber           string                 `json:"company_number"`
	CompanyName             string                 `json:"company_name"`
	CompanyStatus           string                 `json:"company_status"`
	CompanyType             string                 `json:"company_type"`
	DateOfCreation          string                 `json:"date_of_creation"`
	RegisteredOfficeAddress Address                `json:"registered_office_address"`
	SICCodes                []string               `json:"sic_codes"`
	Accounts                *Accounts              `json:"accounts,omitempty"`
	ConfirmationStatement   *ConfirmationStatement `json:"confirmation_statement,omitempty"`
	HasInsolvencyHistory    bool                   `json:"has_insolvency_history,omitempty"`
	HasCharges              bool                   `json:"has_charges,omitempty"`
	Links                   CompanyLinks           `json:"links"`
}

// Accounts carries just the "is something overdue" signal — investigators
// care about the flag, not the full filing schedule.
type Accounts struct {
	Overdue bool `json:"overdue"`
}

type ConfirmationStatement struct {
	Overdue bool `json:"overdue"`
}

type CompanyLinks struct {
	Officers                      string `json:"officers"`
	PersonsWithSignificantControl string `json:"persons_with_significant_control"`
}

// OfficersResponse is returned by GET /company/{company_number}/officers
type OfficersResponse struct {
	Items         []Officer `json:"items"`
	TotalResults  int       `json:"total_results"`
	ActiveCount   int       `json:"active_count"`
	ResignedCount int       `json:"resigned_count"`
}

type Officer struct {
	Name        string       `json:"name"`
	OfficerRole string       `json:"officer_role"`
	AppointedOn string       `json:"appointed_on"`
	ResignedOn  string       `json:"resigned_on,omitempty"`
	Nationality string       `json:"nationality,omitempty"`
	Occupation  string       `json:"occupation,omitempty"`
	Address     Address      `json:"address"`
	DateOfBirth *DateOfBirth `json:"date_of_birth,omitempty"`
	Links       OfficerLinks `json:"links"`

	IdentityVerification *IdentityVerificationDetails `json:"identity_verification_details,omitempty"`
}

// IdentityVerificationDetails is the identity verification record Companies
// House attaches to officers and individual PSCs under the Economic Crime and
// Corporate Transparency Act. Only the fields Diktyon surfaces are decoded.
type IdentityVerificationDetails struct {
	IdentityVerifiedOn                    string `json:"identity_verified_on,omitempty"`
	AppointmentVerificationStartOn        string `json:"appointment_verification_start_on,omitempty"`
	AppointmentVerificationStatementDueOn string `json:"appointment_verification_statement_due_on,omitempty"`
}

type OfficerLinks struct {
	Officer OfficerLinkItem `json:"officer"`
}

type OfficerLinkItem struct {
	Appointments string `json:"appointments"`
}

// PSCResponse is returned by GET /company/{company_number}/persons-with-significant-control
type PSCResponse struct {
	Items        []PSC `json:"items"`
	TotalResults int   `json:"total_results"`
}

type PSC struct {
	Name             string             `json:"name"`
	Kind             string             `json:"kind"` // individual-person-with-significant-control | corporate-entity-person-with-significant-control | ...
	NaturesOfControl []string           `json:"natures_of_control"`
	NotifiedOn       string             `json:"notified_on"`
	Ceased           bool               `json:"ceased,omitempty"`
	CeasedOn         string             `json:"ceased_on,omitempty"`
	Nationality      string             `json:"nationality,omitempty"`
	Address          Address            `json:"address"`
	Identification   *PSCIdentification `json:"identification,omitempty"`
	DateOfBirth      *DateOfBirth       `json:"date_of_birth,omitempty"`

	IdentityVerification *IdentityVerificationDetails `json:"identity_verification_details,omitempty"`
}

func (p *PSC) IsCorporate() bool {
	return strings.Contains(p.Kind, "corporate-entity")
}

// UKRegistrationNumber returns the PSC's Companies House company number, in
// the canonical 8-character form, when the PSC is a UK-registered entity.
// The identification block is free text typed in by the filer, so the
// number and country come in many spellings ("48839", "Sc095000",
// "England & Wales", "Uk"); anything that doesn't normalise to a valid
// Companies House number is treated as non-UK.
func (p *PSC) UKRegistrationNumber() string {
	if p.Identification == nil || p.Identification.RegistrationNumber == "" {
		return ""
	}
	id := p.Identification
	if !id.isUK() {
		return ""
	}
	return normalizeCompanyNumber(id.RegistrationNumber)
}

func (id *PSCIdentification) isUK() bool {
	// "Companies Act" in the legal authority, or "Companies House" as the
	// place registered, are the most reliable UK signals.
	if strings.Contains(strings.ToLower(id.LegalAuthority), "companies act") ||
		strings.Contains(strings.ToLower(id.PlaceRegistered), "companies house") {
		return true
	}
	c := normalizeCountry(id.CountryRegistered)
	if c == "" || strings.HasPrefix(c, "united kingdom") {
		return true
	}
	switch c {
	case "uk", "gb", "great britain", "britain",
		"england", "wales", "scotland", "northern ireland",
		"england and wales":
		return true
	}
	return false
}

// normalizeCountry lowercases a free-text country, spells out "&" and drops
// dots and repeated spaces, so "England & Wales" and "U.K." compare equal to
// "england and wales" and "uk".
func normalizeCountry(s string) string {
	s = strings.ToLower(strings.ReplaceAll(s, "&", " and "))
	s = strings.ReplaceAll(s, ".", "")
	return strings.Join(strings.Fields(s), " ")
}

// normalizeCompanyNumber returns s as an 8-character Companies House company
// number: upper case, with the digits zero-padded after any letter prefix
// ("48839" → "00048839", "Sc095000" → "SC095000", "R123" → "R0000123").
// It returns "" when s isn't shaped like a Companies House number.
func normalizeCompanyNumber(s string) string {
	s = strings.ToUpper(strings.Join(strings.Fields(s), ""))
	prefix := strings.TrimRightFunc(s, func(r rune) bool { return r >= '0' && r <= '9' })
	digits := s[len(prefix):]
	if len(prefix) > 2 || digits == "" || len(s) > 8 {
		return ""
	}
	for _, r := range prefix {
		if r < 'A' || r > 'Z' {
			return ""
		}
	}
	return prefix + strings.Repeat("0", 8-len(s)) + digits
}

type PSCIdentification struct {
	LegalAuthority     string `json:"legal_authority"`
	LegalForm          string `json:"legal_form"`
	RegistrationNumber string `json:"registration_number,omitempty"`
	CountryRegistered  string `json:"country_registered,omitempty"`
	PlaceRegistered    string `json:"place_registered,omitempty"`
}

// AppointmentsResponse is returned by GET /officers/{officer_id}/appointments
type AppointmentsResponse struct {
	Items        []Appointment `json:"items"`
	TotalResults int           `json:"total_results"`
	Name         string        `json:"name"`
}

type Appointment struct {
	AppointedTo AppointedTo `json:"appointed_to"`
	Name        string      `json:"name"`
	Role        string      `json:"role"`
	AppointedOn string      `json:"appointed_on"`
	ResignedOn  string      `json:"resigned_on,omitempty"`
}

type AppointedTo struct {
	CompanyNumber string `json:"company_number"`
	CompanyName   string `json:"company_name"`
	CompanyStatus string `json:"company_status"`
}

type Address struct {
	AddressLine1 string `json:"address_line_1"`
	AddressLine2 string `json:"address_line_2,omitempty"`
	Locality     string `json:"locality,omitempty"`
	Region       string `json:"region,omitempty"`
	PostalCode   string `json:"postal_code,omitempty"`
	Country      string `json:"country,omitempty"`
}

func (a Address) Snippet() string {
	var parts []string
	if a.AddressLine1 != "" {
		parts = append(parts, a.AddressLine1)
	}
	if a.Locality != "" {
		parts = append(parts, a.Locality)
	}
	if a.PostalCode != "" {
		parts = append(parts, a.PostalCode)
	}
	return strings.Join(parts, ", ")
}

type DateOfBirth struct {
	Month int `json:"month"`
	Year  int `json:"year"`
}

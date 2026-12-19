package uk

import "testing"

func TestAddressSnippet(t *testing.T) {
	cases := []struct {
		addr Address
		want string
	}{
		{
			Address{AddressLine1: "1 Test St", Locality: "London", PostalCode: "EC1A 1AA"},
			"1 Test St, London, EC1A 1AA",
		},
		{Address{AddressLine1: "2 High St"}, "2 High St"},
		{Address{}, ""},
	}
	for _, c := range cases {
		if got := c.addr.Snippet(); got != c.want {
			t.Errorf("Snippet() = %q, want %q", got, c.want)
		}
	}
}

func TestPSCIsCorporate(t *testing.T) {
	if !(&PSC{Kind: "corporate-entity-person-with-significant-control"}).IsCorporate() {
		t.Error("expected corporate PSC to be corporate")
	}
	if (&PSC{Kind: "individual-person-with-significant-control"}).IsCorporate() {
		t.Error("expected individual PSC not to be corporate")
	}
}

func TestPSCUKRegistrationNumber(t *testing.T) {
	cases := []struct {
		name string
		psc  PSC
		want string
	}{
		{
			name: "companies act authority",
			psc: PSC{Identification: &PSCIdentification{
				LegalAuthority:     "Companies Act 2006",
				RegistrationNumber: "12345678",
			}},
			want: "12345678",
		},
		{
			name: "UK country registered",
			psc: PSC{Identification: &PSCIdentification{
				CountryRegistered:  "England and Wales",
				RegistrationNumber: "87654321",
			}},
			want: "87654321",
		},
		{
			name: "foreign registration",
			psc: PSC{Identification: &PSCIdentification{
				CountryRegistered:  "Germany",
				RegistrationNumber: "HRB12345",
			}},
			want: "",
		},
		// The cases below are shaped like real Companies House filings.
		{
			name: "ampersand country, unpadded number",
			psc: PSC{Identification: &PSCIdentification{
				LegalAuthority:     "England And Wales",
				CountryRegistered:  "England & Wales",
				RegistrationNumber: "48839",
			}},
			want: "00048839",
		},
		{
			name: "England And Wales spelled out",
			psc: PSC{Identification: &PSCIdentification{
				LegalAuthority:     "England And Wales",
				CountryRegistered:  "England And Wales",
				RegistrationNumber: "00002065",
			}},
			want: "00002065",
		},
		{
			name: "Uk country",
			psc: PSC{Identification: &PSCIdentification{
				LegalAuthority:     "Uk Law",
				CountryRegistered:  "Uk",
				RegistrationNumber: "10383571",
			}},
			want: "10383571",
		},
		{
			name: "Scottish number with lower-case prefix",
			psc: PSC{Identification: &PSCIdentification{
				LegalAuthority:     "United Kingdom (Scotland)",
				CountryRegistered:  "Scotland",
				RegistrationNumber: "Sc095000",
			}},
			want: "SC095000",
		},
		{
			name: "Companies House as place registered",
			psc: PSC{Identification: &PSCIdentification{
				LegalAuthority:     "English Law",
				CountryRegistered:  "Great Britain",
				PlaceRegistered:    "Companies House",
				RegistrationNumber: "5659803",
			}},
			want: "05659803",
		},
		{
			name: "United Kingdom with region",
			psc: PSC{Identification: &PSCIdentification{
				LegalAuthority:     "Law Of The United Kingdom",
				CountryRegistered:  "United Kingdom (England)",
				RegistrationNumber: "07148670",
			}},
			want: "07148670",
		},
		{
			name: "New South Wales is not Wales",
			psc: PSC{Identification: &PSCIdentification{
				LegalAuthority:     "Corporations Act 2001",
				CountryRegistered:  "New South Wales",
				RegistrationNumber: "123456",
			}},
			want: "",
		},
		{
			name: "foreign number on a US company",
			psc: PSC{Identification: &PSCIdentification{
				LegalAuthority:     "Delaware General Corporation Law",
				CountryRegistered:  "United States",
				RegistrationNumber: "5337982",
			}},
			want: "",
		},
		{
			name: "UK country but not a Companies House number",
			psc: PSC{Identification: &PSCIdentification{
				CountryRegistered:  "United Kingdom",
				RegistrationNumber: "M-492,129",
			}},
			want: "",
		},
		{
			name: "no identification",
			psc:  PSC{},
			want: "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.psc.UKRegistrationNumber(); got != c.want {
				t.Errorf("UKRegistrationNumber() = %q, want %q", got, c.want)
			}
		})
	}
}

func TestNormalizeCompanyNumber(t *testing.T) {
	cases := map[string]string{
		"12345678":  "12345678",
		"48839":     "00048839",
		"2904587":   "02904587",
		"Sc095000":  "SC095000",
		"sc 95000":  "SC095000",
		"NI012345":  "NI012345",
		"R123":      "R0000123",
		"OC301234":  "OC301234",
		" 00002065": "00002065",
		"123456789": "",
		"SC1234567": "",
		"ABC12345":  "",
		"M-492,129": "",
		"HRB12345":  "",
		"SC":        "",
		"":          "",
	}
	for in, want := range cases {
		if got := normalizeCompanyNumber(in); got != want {
			t.Errorf("normalizeCompanyNumber(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCeasedOn(t *testing.T) {
	cases := []struct {
		name string
		psc  PSC
		want string
	}{
		{"ceased with date", PSC{Ceased: true, CeasedOn: "2018-04-01"}, "2018-04-01"},
		{"ceased flag without date", PSC{Ceased: true}, "ceased"},
		{"current", PSC{}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ceasedOn(&c.psc); got != c.want {
				t.Errorf("ceasedOn() = %q, want %q", got, c.want)
			}
		})
	}
}

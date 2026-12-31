package policy

import (
	"bytes"
	"encoding/json"
)

const (
	PrincipalAll = "*"

	PrincipalKindAll       = "All"
	PrincipalKindAWS       = "AWS"
	PrincipalKindCanonical = "CanonicalUser"
	PrincipalKindFederated = "Federated"
	PrincipalKindService   = "Service"
)

// Principal is a Principal in a policy document.
type Principal struct {
	principal *principal
	str       string
}

// Equal returns true if the Principal is equal to the other Principal.
func (p *Principal) Equal(other *Principal) bool {
	if p == nil && other == nil {
		return true
	}
	if p == nil || other == nil {
		return false
	}

	if p.str != other.str {
		return false
	}
	return p.principal.Equal(other.principal)
}

// AddService adds one or more services to the Principal.
func (p *Principal) AddService(service ...string) {
	if p.principal == nil {
		p.principal = &principal{}
	}
	p.principal.AddService(service...)
}

// AddAWS adds one or more AWS accounts to the Principal.
func (p *Principal) AddAWS(aws ...string) {
	if p.principal == nil {
		p.principal = &principal{}
	}
	p.principal.AddAWS(aws...)
}

// AddCanonicalUser adds one or more canonical users to the Principal.
func (p *Principal) AddCanonicalUser(canonicalUser ...string) {
	if p.principal == nil {
		p.principal = &principal{}
	}
	p.principal.AddCanonicalUser(canonicalUser...)
}

// AddFederated adds one or more federated users to the Principal.
func (p *Principal) AddFederated(federated ...string) {
	if p.principal == nil {
		p.principal = &principal{}
	}
	p.principal.AddFederated(federated...)
}

func newPrincipalFromString(s string) *Principal {
	return &Principal{
		str: s,
	}
}

// NewGlobalPrincipal creates a new Principal that matches all principals.
func NewGlobalPrincipal() *Principal {
	return newPrincipalFromString(PrincipalAll)
}

// NewServicePrincipal creates a new Principal that matches a service.
func NewServicePrincipal(service ...string) *Principal {
	return &Principal{
		principal: &principal{
			Service: NewStringOrSlice(true, service...),
		},
	}
}

// NewAWSPrincipal creates a new Principal that matches an AWS account.
func NewAWSPrincipal(aws ...string) *Principal {
	return &Principal{
		principal: &principal{
			AWS: NewStringOrSlice(true, aws...),
		},
	}
}

// NewCanonicalUserPrincipal creates a new Principal that matches a canonical user.
func NewCanonicalUserPrincipal(canonicalUser ...string) *Principal {
	return &Principal{
		principal: &principal{
			CanonicalUser: NewStringOrSlice(true, canonicalUser...),
		},
	}
}

// NewFederatedPrincipal creates a new Principal that matches a federated user.
func NewFederatedPrincipal(federated ...string) *Principal {
	return &Principal{
		principal: &principal{
			Federated: NewStringOrSlice(true, federated...),
		},
	}
}

func (p *Principal) UnmarshalJSON(data []byte) error {
	var tmp interface{}
	err := json.Unmarshal(data, &tmp)
	if err != nil {
		return err
	}
	str, ok := tmp.(string)
	if ok {
		*p = Principal{str: str}
		return nil
	}
	principal := &principal{}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(principal)
	if err != nil {
		return err
	}
	*p = Principal{principal: principal}
	return nil
}

func (p *Principal) MarshalJSON() ([]byte, error) {
	buf := bytes.Buffer{}
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	var v any = p.principal
	if p.str != "" {
		v = p.str
	}
	err := enc.Encode(v)
	return bytes.TrimSpace(buf.Bytes()), err
}

// Kinds returns the kinds of the Principal.
func (p *Principal) Kinds() []string {
	if p == nil {
		return []string{}
	}
	if p.str == PrincipalAll {
		return []string{PrincipalKindAll}
	}
	resp := []string{}
	if p.principal == nil {
		return resp
	}
	if p.principal.AWS != nil {
		resp = append(resp, PrincipalKindAWS)
	}
	if p.principal.CanonicalUser != nil {
		resp = append(resp, PrincipalKindCanonical)
	}
	if p.principal.Federated != nil {
		resp = append(resp, PrincipalKindFederated)
	}
	if p.principal.Service != nil {
		resp = append(resp, PrincipalKindService)
	}
	return resp
}

// AWS returns the AWS accounts of the Principal.
func (p *Principal) AWS() *StringOrSlice {
	if p == nil || p.principal == nil {
		return nil
	}
	return p.principal.AWS
}

// CanonicalUser returns the canonical users of the Principal.
func (p *Principal) CanonicalUser() *StringOrSlice {
	if p == nil || p.principal == nil {
		return nil
	}
	return p.principal.CanonicalUser
}

// Federated returns the federated users of the Principal.
func (p *Principal) Federated() *StringOrSlice {
	if p == nil || p.principal == nil {
		return nil
	}
	return p.principal.Federated
}

// Service returns the services of the Principal.
func (p *Principal) Service() *StringOrSlice {
	if p == nil || p.principal == nil {
		return nil
	}
	return p.principal.Service
}

// principal is a json-serializable type in a policy document.
type principal struct {
	AWS           *StringOrSlice `json:"AWS,omitempty"`
	CanonicalUser *StringOrSlice `json:"CanonicalUser,omitempty"`
	Federated     *StringOrSlice `json:"Federated,omitempty"`
	Service       *StringOrSlice `json:"Service,omitempty"`
}

func (p *principal) AddAWS(aws ...string) {
	if p.AWS == nil {
		p.AWS = NewStringOrSlice(true, aws...)
		return
	}
	p.AWS.Add(aws...)
}
func (p *principal) AddCanonicalUser(canonicalUser ...string) {
	if p.CanonicalUser == nil {
		p.CanonicalUser = NewStringOrSlice(true, canonicalUser...)
		return
	}
	p.CanonicalUser.Add(canonicalUser...)
}
func (p *principal) AddFederated(federated ...string) {
	if p.Federated == nil {
		p.Federated = NewStringOrSlice(true, federated...)
		return
	}
	p.Federated.Add(federated...)
}
func (p *principal) AddService(service ...string) {
	if p.Service == nil {
		p.Service = NewStringOrSlice(true, service...)
		return
	}
	p.Service.Add(service...)
}

func (p *principal) Equal(other *principal) bool {
	if p == nil && other == nil {
		return true
	}
	if p == nil || other == nil {
		return false
	}
	return p.AWS.Equal(other.AWS) &&
		p.CanonicalUser.Equal(other.CanonicalUser) &&
		p.Federated.Equal(other.Federated) &&
		p.Service.Equal(other.Service)
}

package policy_test

import (
	"encoding/json/v2"
	"errors"
	"fmt"

	"github.com/micahhausler/aws-iam-policy/policy"
)

// With encoding/json/v2, RejectUnknownMembers applies to the whole policy.
func Example_jsonV2() {
	in := []byte(`{
		"Version": "2012-10-17",
		"Foo": "hypothetical new field",
		"Statement": [{"Effect": "Allow", "Action": "s3:GetObject", "Resource": "*"}]
	}`)
	var p policy.Policy
	err := json.Unmarshal(in, &p, json.RejectUnknownMembers(true))
	if serr, ok := errors.AsType[*json.SemanticError](err); ok {
		fmt.Println(serr.Err, serr.JSONPointer)
	}
	// Output:
	// unknown object member name /Foo
}

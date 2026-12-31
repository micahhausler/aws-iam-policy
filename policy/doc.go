/*
Package policy implements types for [AWS's IAM policy grammar] and supports JSON serialization and deserialization.
The types work with both encoding/json and encoding/json/v2.
In a policy's statements, encoding/json/v2 rejects unknown fields unless the caller sets RejectUnknownMembers, and sorts condition keys unless the caller sets Deterministic or passes DefaultOptionsV2.
A type that embeds [StatementOrSlice], [Principal], [StringOrSlice], or [ConditionValue] and customizes its JSON needs its own UnmarshalJSONFrom and MarshalJSONTo methods for encoding/json/v2.
No validation is performed on the policy, so it is possible to create invalid policies.

Here is an example that creates a policy document using this package.

	package main

	import (
		"encoding/json"
		"fmt"
		"github.com/micahhausler/aws-iam-policy/policy"
	)

	func main() {
		p := policy.Policy{
			Version: policy.VersionLatest,
			Statements: policy.NewStatementOrSlice(policy.Statement{
				Sid:       "S3Access",
				Effect:    policy.EffectAllow,
				Principal: policy.NewAWSPrincipal("arn:aws:iam::123456789012:role/my-role"),
				Action:    policy.NewStringOrSlice(true, "s3:GetObject"),
				Resource:  policy.NewStringOrSlice(true, "arn:aws:s3:::examplebucket/AWSLogs/123456789012/*"),
			}),
		}
		b, err := json.MarshalIndent(p, "", "  ")
		if err != nil {
			panic(err)
		}
		fmt.Println(string(b))
	}

[AWS's IAM policy grammar]: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_grammar.html
*/
package policy

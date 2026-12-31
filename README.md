# aws-iam-policy

[![Go Reference](https://pkg.go.dev/badge/github.com/micahhausler/aws-iam-policy.svg)](https://pkg.go.dev/github.com/micahhausler/aws-iam-policy)
[![Tests](https://github.com/micahhausler/aws-iam-policy/actions/workflows/test.yml/badge.svg)](https://github.com/micahhausler/aws-iam-policy/actions/workflows/test.yml)
[![codecov](https://codecov.io/gh/micahhausler/aws-iam-policy/branch/main/graph/badge.svg)](https://codecov.io/gh/micahhausler/aws-iam-policy)

*Go types for reading, writing, and comparing AWS IAM policy documents.*

**Note**: This package is individually maintained and not supported by Amazon, AWS, or whoever employs the author.

In the [IAM policy grammar](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_grammar.html), `Action` can be a string or a list, `Statement` an object or a list, and `Principal` the string `"*"` or an object.
Go's `encoding/json` can't map several JSON types to one typed struct field without custom code, and by default it silently drops fields it doesn't know.

The `policy` package has a type for each part of the grammar and works with `encoding/json` and `encoding/json/v2`.
It reads every form, keeps a string a string and a list a list when it writes the policy back, and returns an error for a statement field it doesn't know.
[Strict decoding](#safety) does the same for the policy's top-level fields.

No validation is performed on the policy's string content, so it is possible to create invalid policies that are grammatically correct, such as one with a misspelled action.
[IAM Access Analyzer](https://docs.aws.amazon.com/IAM/latest/UserGuide/access-analyzer-policy-validation.html) can validate the finished document.

Features include:

- **Order-independent comparison.** `Equal` treats two policies as the same when only the order of their statements or values differs, or when one has a string where the other has a one-item list.
- **No third-party dependencies.** The package imports only the standard library.

## Install

The package needs Go 1.27 or later:

```sh
go get github.com/micahhausler/aws-iam-policy
```

## Example

This program prints a bucket policy that lets CloudTrail write its logs:

```go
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
			Sid:       "CloudTrailWrite",
			Effect:    policy.EffectAllow,
			Principal: policy.NewServicePrincipal("cloudtrail.amazonaws.com"),
			Action:    policy.NewStringOrSlice(true, "s3:PutObject"),
			Resource:  policy.NewStringOrSlice(true, "arn:aws:s3:::examplebucket/AWSLogs/111122223333/*"),
			Condition: map[string]map[string]*policy.ConditionValue{
				"StringEquals": {
					"s3:x-amz-acl": policy.NewConditionValueString(true, "bucket-owner-full-control"),
				},
			},
		}),
	}
	out, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(out))
}
```

```json
{
  "Statement": [
    {
      "Action": "s3:PutObject",
      "Condition": {
        "StringEquals": {
          "s3:x-amz-acl": "bucket-owner-full-control"
        }
      },
      "Effect": "Allow",
      "Principal": {
        "Service": "cloudtrail.amazonaws.com"
      },
      "Resource": "arn:aws:s3:::examplebucket/AWSLogs/111122223333/*",
      "Sid": "CloudTrailWrite"
    }
  ],
  "Version": "2012-10-17"
}
```

Each `true` writes a single value as a string instead of a list.

## Safety

With `encoding/json`, an unknown field inside a policy's statements or their `Principal` is always an error, so a misspelled or new field such as `Actoin` isn't silently dropped.
Go doesn't pass decoder options such as `DisallowUnknownFields` to a custom `UnmarshalJSON` method ([golang/go#41144](https://github.com/golang/go/issues/41144)), so the package sets that option itself for statements and principals.

`json.Unmarshal` ignores unknown fields at the top level of the policy.
A program that modifies an existing policy, or reads one it didn't create, should use a decoder with `DisallowUnknownFields` set.
This example fails because `"Foo"` isn't part of the policy grammar:

```go
invalidPolicyJSON := `{
  "Version": "2012-10-17",
  "Foo": "hypothetical new field",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Service": "cloudtrail.amazonaws.com"
      },
      "Action": "s3:PutObject",
      "Resource": "arn:aws:s3:::examplebucket/AWSLogs/111122223333/*"
    }
  ]
}`
var p policy.Policy
decoder := json.NewDecoder(strings.NewReader(invalidPolicyJSON))
decoder.DisallowUnknownFields()
if err := decoder.Decode(&p); err != nil {
	fmt.Println(err)
}
// Output:
// json: unknown field "Foo"
```

Both ways of decoding report an unknown principal type inside `Principal` as an error.

## encoding/json/v2

With `encoding/json/v2`, the caller's options apply to the whole policy, including statements and principals.
A program that modifies an existing policy, or reads one it didn't create, should reject unknown fields everywhere:

```go
var p policy.Policy
err := json.Unmarshal(data, &p, json.RejectUnknownMembers(true))
```

Without that option, an unknown field at the top level of the policy is ignored.
Names are case-sensitive in v2, so a lowercase `"statement"` counts as unknown.
Duplicate names and invalid UTF-8 are errors by default in v2.

The package changes two v2 defaults for the statements of a `Policy` or `StatementOrSlice`:

- An unknown field is an error unless the caller passes `json.RejectUnknownMembers(false)`.
- Condition keys are sorted unless the caller passes `json.Deterministic(false)` or `json.DefaultOptionsV2()`.

### Standalone statements

`Statement` is a plain struct, and the package's defaults don't apply when a program decodes or encodes a `policy.Statement` or `[]policy.Statement` directly.
Both `encoding/json` and `encoding/json/v2` then ignore unknown fields unless the caller rejects them.
With v2, `json.RejectUnknownMembers(true)` rejects them and `json.Deterministic(true)` sorts condition keys.

### Embedded types

A type that embeds `StatementOrSlice`, `Principal`, `StringOrSlice`, or `ConditionValue` inherits its v2 methods, and v2 prefers those over the outer type's `UnmarshalJSON` and `MarshalJSON`.
Any validation in the outer type's `UnmarshalJSON` is skipped without an error.
Such a type needs its own `UnmarshalJSONFrom` and `MarshalJSONTo` methods.

### Upgrading to v0.5.0

Programs that already used `encoding/json/v2` with an earlier version of this package see these changes:

- A wrong-case name inside a statement, such as `"action"`, is an error unless the caller passes `json.MatchCaseInsensitiveNames(true)`.
- A type that embeds one of the package's types needs [its own v2 methods](#embedded-types).
- Writing a string with invalid UTF-8 is an error unless the caller passes `jsontext.AllowInvalidUTF8(true)`.
- A `null` condition operator is written back as `{}` unless the caller passes `json.FormatNilMapAsNull(true)`.
- With `jsontext.AllowDuplicateNames(true)`, a repeated condition operator merges its keys instead of keeping only the last one.
- After a statement fails to decode, a `jsontext.Decoder` stops inside that statement instead of after it, and the program shouldn't keep reading from it.

### Performance

On the AWS managed policies, `encoding/json/v2` decodes into `Policy` about 4.5 times as fast as `encoding/json` and encodes about 2.4 times as fast.
The gain comes from this package's v2 methods, because v2 takes about as long as `encoding/json` when it has to call the v1 methods.

These commands download the policies, which needs AWS credentials, and run the comparison:

```sh
make update-fixtures
go test -run '^$' -bench ManagedPolicies ./policy
```

## License

[MIT License](LICENSE)

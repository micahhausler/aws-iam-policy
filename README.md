# aws-iam-policy

[![Go Reference](https://pkg.go.dev/badge/github.com/micahhausler/aws-iam-policy.svg)](https://pkg.go.dev/github.com/micahhausler/aws-iam-policy)
[![Tests](https://github.com/micahhausler/aws-iam-policy/actions/workflows/test.yml/badge.svg)](https://github.com/micahhausler/aws-iam-policy/actions/workflows/test.yml)
[![codecov](https://codecov.io/gh/micahhausler/aws-iam-policy/branch/main/graph/badge.svg)](https://codecov.io/gh/micahhausler/aws-iam-policy)

*Go types for reading, writing, and comparing AWS IAM policy documents.*

**Note**: This package is individually maintained and not supported by Amazon, AWS, or whoever employs the author.

In the [IAM policy grammar](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_grammar.html), `Action` can be a string or a list, `Statement` an object or a list, and `Principal` the string `"*"` or an object.
Go's `encoding/json` can't map several JSON types to one typed struct field without custom code, and by default it silently drops fields it doesn't know.

The `policy` package has a type for each part of the grammar and works with `encoding/json`.
It reads every form, keeps a string a string and a list a list when it writes the policy back, and returns an error for a statement field it doesn't know.
[Strict decoding](#safety) does the same for the policy's top-level fields.

No validation is performed on the policy's string content, so it is possible to create invalid policies that are grammatically correct, such as one with a misspelled action.
[IAM Access Analyzer](https://docs.aws.amazon.com/IAM/latest/UserGuide/access-analyzer-policy-validation.html) can validate the finished document.

Features include:

- **Order-independent comparison.** `Equal` treats two policies as the same when only the order of their statements or values differs, or when one has a string where the other has a one-item list.
- **No third-party dependencies.** The package imports only the standard library.

## Install

The package needs Go 1.21 or later:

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

An unknown field inside a statement or its `Principal` is always an error, so a misspelled or new field such as `Actoin` isn't silently dropped.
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

## License

[MIT License](LICENSE)

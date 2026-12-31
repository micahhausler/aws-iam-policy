# Contributing

## Tests

`make test` runs the tests.
`make update-fixtures` downloads the AWS managed policies with your AWS credentials, and later test runs include them.
The download needs `iam:ListPolicies`, `iam:GetPolicyVersion`, and `jq`.

## Managed policy tests

The [Managed policies](.github/workflows/managed-policies.yml) workflow downloads every attachable AWS managed policy each month and tests that it survives a round trip through the package.
It signs in to AWS through GitHub's OIDC provider, with a role from [this CloudFormation template](hack/managed-policies-role.yml).

This command creates the role and the OIDC provider:

```sh
aws cloudformation deploy --stack-name aws-iam-policy-fixtures --template-file hack/managed-policies-role.yml --capabilities CAPABILITY_IAM
```

An AWS account can hold only one GitHub OIDC provider, so an account that already has one needs `--parameter-overrides CreateOIDCProvider=false` on that command.
The existing provider must list `sts.amazonaws.com` as an audience.

The workflow reads the role's ARN, which is the stack's `RoleArn` output, from a repository variable:

```sh
gh variable set AWS_FIXTURES_ROLE_ARN --body "arn:aws:iam::111122223333:role/ROLE_NAME"
```

The role trusts only the `main` branch, so a manual run from another branch can't sign in.
GitHub disables scheduled workflows in a public repository after 60 days without activity, and `gh workflow enable managed-policies.yml` turns this one back on.

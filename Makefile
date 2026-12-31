COVERAGE=cover.out
FIXTURES=policy/test_fixtures/managed-policies
PARALLEL=8

test:
	go test -v -coverprofile=$(COVERAGE) ./...

cover: test
	go tool cover -func=$(COVERAGE)

clean:
	go clean -testcache
	rm -rf ./$(COVERAGE)


# This downloads all the latest AWS IAM policies and stores them in the
# managed-policies directory. We don't store them in the repo because they
# change frequently and include well over a thousand files.
update-fixtures: SHELL=/bin/bash
update-fixtures: export AWS_RETRY_MODE=adaptive
update-fixtures: export AWS_MAX_ATTEMPTS=10
update-fixtures:
	mkdir -p $(FIXTURES)
	set -eo pipefail; \
	aws iam list-policies --scope AWS --query 'Policies[?IsAttachable].[PolicyName,Arn,DefaultVersionId]' --output text | \
		xargs -n 3 -P $(PARALLEL) sh -c ' \
			echo "$$1"; \
			doc=$$(aws iam get-policy-version --policy-arn "$$2" --version-id "$$3" --query PolicyVersion.Document --output json) || exit 1; \
			printf "%s\n" "$$doc" | jq -S . > "$(FIXTURES)/$$1.json"' _

.PHONY: test cover clean update-fixtures

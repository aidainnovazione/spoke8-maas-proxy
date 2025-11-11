.PHONY: release publish

release:
	goreleaser release --snapshot --clean

publish:
	goreleaser --clean --skip=validate --skip=announce
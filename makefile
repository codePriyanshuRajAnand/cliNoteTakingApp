build:
	@go build -o cliNoteTakingApp .

run: build
	@.\cliNoteTakingApp

# the mock of the strew's Ground, made by uber's mockgen: ground that is
# told what it will be asked and what it answers.
go tool mockgen -destination mocks/ground.go -package mocks \
	github.com/janearc/slayer/manufacture/strew Ground

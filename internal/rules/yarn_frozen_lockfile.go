package rules

func init() {
	registerFrozenLockfileRule("yarn", "Your lockfile needs to be updated, but yarn was run with `--frozen-lockfile`")
}

package rules

func init() {
	registerFrozenLockfileRule("pnpm", "ERR_PNPM_OUTDATED_LOCKFILE")
}

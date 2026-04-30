# Compare Two Trees

This example checks whether two binary trees are structurally identical and contain the same values in matching positions. The recursion stops early as soon as it sees a missing node mismatch or different values. That makes it a good exercise for thinking about base cases and how recursive calls combine into a final answer. The shared `tree` and `tree2` fixtures make it easy to test both matching and non-matching cases.

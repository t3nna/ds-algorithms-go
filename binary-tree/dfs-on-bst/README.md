# BST Search

This example searches a binary search tree by using the ordering rule to skip half the tree at each step. If the target is larger than the current value it goes right, otherwise it goes left. That makes the search more efficient than a full traversal when the tree keeps BST ordering. The `tree` and `tree2` fixtures let you try both successful and unsuccessful lookups against slightly different shapes.

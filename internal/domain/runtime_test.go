package domain

import "testing"

func TestEqualComparesRetryBudgetsByValue(t *testing.T) {
	budgeted := fullRoute()
	budgeted.RetryPolicy = &RetryPolicy{RequestMaxRetries: new(uint64), StreamMaxRetries: new(uint64)}
	cloned := budgeted
	cloned.RetryPolicy = budgeted.RetryPolicy.Clone()
	if !budgeted.Equal(cloned) {
		t.Fatal("equal retry budgets held through different pointers changed the comparison")
	}
	changed := cloned
	changed.RetryPolicy.StreamMaxRetries = new(uint64)
	*changed.RetryPolicy.StreamMaxRetries = 1
	if budgeted.Equal(changed) {
		t.Fatal("a changed stream budget left the route equal")
	}
}

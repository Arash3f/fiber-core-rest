package user_test

import (
	"testing"

	"fiber-core-rest/internal/user"
)

func TestOrderClauseDefaultsAndRejectsUnknown(t *testing.T) {
	clause, err := user.OrderClause("", true)
	if err != nil || clause != `"createdDate" ASC, "id" ASC` {
		t.Fatalf("clause=%s err=%v", clause, err)
	}
	clause, err = user.OrderClause("username", false)
	if err != nil || clause != `"username" ASC` {
		t.Fatalf("clause=%s err=%v", clause, err)
	}
	if _, err := user.OrderClause("email", true); err == nil {
		t.Fatal("expected invalid sort")
	}
}

func TestLikeContainsEscapesWildcards(t *testing.T) {
	if got := user.LikeContains(`100%_a`); got != `%100\%\_a%` {
		t.Fatalf("got %s", got)
	}
}

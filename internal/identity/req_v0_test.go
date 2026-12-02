package identity_test

import (
	"context"
	"testing"
	"time"

	"github.com/teamthy/meterly/internal/notifications"
	"github.com/teamthy/meterly/internal/store/memstore"
)

func TestREQ019_LoginRequiresUserVerification(t *testing.T) {
	TestLoginRequiresUserVerification(t)
}

func TestREQ022_ContactChangeKeepsAccountID(t *testing.T) {
	st := memstore.New()
	ctx := context.Background()
	id, err := st.Repos().Users().EnsureByExternalID(ctx, "oidc|ada")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Repos().Users().UpsertContacts(ctx, notifications.UserContacts{
		UserID: id, DisplayName: "Ada", UpdatedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}
	again, err := st.Repos().Users().EnsureByExternalID(ctx, "oidc|ada")
	if err != nil {
		t.Fatal(err)
	}
	if again != id {
		t.Fatalf("account id changed %s -> %s", id, again)
	}
	ext, err := st.Repos().Users().ExternalID(ctx, id)
	if err != nil || ext != "oidc|ada" {
		t.Fatalf("external id %q %v", ext, err)
	}
}

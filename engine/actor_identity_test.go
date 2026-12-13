package engine

import (
	"github.com/metatube-community/metatube-sdk-go/model"
	"testing"
)

func TestActorIdentity(t *testing.T) {
	t.Setenv("ROC_AV_ACTORS", "A=10;AA=20")
	if reviewedActor("AA") != "20" || reviewedActor("a") != "" || reviewedActor("A") != "10" {
		t.Fatal("mapping must be exact")
	}
	a := &model.ActorSearchResult{Provider: "AV-LEAGUE", ID: "10", Name: "A"}
	b := &model.ActorSearchResult{Provider: "AV-LEAGUE", ID: "11", Name: "A"}
	if exactActorID("A", []*model.ActorSearchResult{a, a}) != "10" || exactActorID("A", []*model.ActorSearchResult{a, b}) != "" || exactActorID("AA", []*model.ActorSearchResult{a}) != "" {
		t.Fatal("ambiguous or partial match")
	}
}

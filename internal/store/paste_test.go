package store

import (
	"testing"

	"github.com/irfanekon/snippy/pkg/util"
)

func TestGenerateID(t *testing.T) {
	id1 := GenerateID()
	id2 := GenerateID()

	if len(id1) != 12 {
		t.Errorf("expected ID length 12, got %d", len(id1))
	}
	if id1 == id2 {
		t.Error("expected different IDs")
	}
}

func TestRandomString(t *testing.T) {
	s1 := util.RandomString(16)
	s2 := util.RandomString(16)

	if len(s1) != 16 {
		t.Errorf("expected length 16, got %d", len(s1))
	}
	if s1 == s2 {
		t.Error("expected different strings")
	}
}

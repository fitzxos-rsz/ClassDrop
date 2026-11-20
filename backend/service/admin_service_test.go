package service

import (
	"context"
	"github.com/google/uuid"
	"plataformaweb/backend/domain"
	"testing"
)

type adminStub struct{ active bool }

func (s *adminStub) CreateUser(context.Context, string, string, string, string) (uuid.UUID, error) {
	return uuid.New(), nil
}
func (s *adminStub) SetUserActive(context.Context, uuid.UUID, bool) error {
	s.active = true
	return nil
}
func (s *adminStub) SetPasswordTemporary(context.Context, uuid.UUID, string) error { return nil }
func (s *adminStub) SetPassword(context.Context, uuid.UUID, string) error          { return nil }
func (s *adminStub) SetUserRoles(context.Context, uuid.UUID, []uuid.UUID) error    { return nil }
func (s *adminStub) CreateRole(context.Context, string, []uuid.UUID) (uuid.UUID, error) {
	return uuid.New(), nil
}
func (s *adminStub) SetRole(context.Context, uuid.UUID, string, []uuid.UUID) error { return nil }
func TestCannotDeactivateSelf(t *testing.T) {
	r := &adminStub{}
	s := NewAdminService(r)
	id := uuid.New()
	err := s.SetActive(context.Background(), id, id, false)
	if err == nil {
		t.Fatal("expected rejection")
	}
	if _, ok := err.(*domain.AppError); !ok {
		t.Fatalf("unexpected error %v", err)
	}
	if r.active {
		t.Fatal("repository must not be called")
	}
}

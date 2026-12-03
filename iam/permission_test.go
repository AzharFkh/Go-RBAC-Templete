package iam

import (
	"rbac-apply/models"
	"sync"
	"testing"
)

func TestPermissionCacheOperations(t *testing.T) {
	c := NewInMemoryPermissionCache()

	if _, ok := c.Get(1); ok {
		t.Fatal("expected cache miss for user 1")
	}

	c.Set(1, []string{"pages:read", "pages:create"})
	c.Set(2, []string{"pages:read"})

	perms, ok := c.Get(1)
	if !ok || len(perms) != 2 {
		t.Fatalf("expected 2 permissions for user 1, got %v (ok=%v)", perms, ok)
	}

	c.InvalidateUser(1)
	if _, ok := c.Get(1); ok {
		t.Fatal("expected user 1 to be invalidated")
	}
	if _, ok := c.Get(2); !ok {
		t.Fatal("expected user 2 to remain cached")
	}

	c.InvalidateAll()
	if _, ok := c.Get(2); ok {
		t.Fatal("expected all entries to be cleared")
	}
}

func TestPermissionCacheConcurrency(t *testing.T) {
	c := NewInMemoryPermissionCache()
	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func(id uint) {
			defer wg.Done()
			c.Set(id%5, []string{"pages:read"})
			c.Get(id % 5)
		}(uint(i))
		go func(id uint) {
			defer wg.Done()
			c.Get(id % 5)
			if id%10 == 0 {
				c.InvalidateUser(id % 5)
			}
		}(uint(i))
	}
	wg.Wait()
}

func TestExtractUniquePermissions(t *testing.T) {
	roles := []models.Role{
		{
			Name: "user",
			Permissions: []models.Permission{
				{Name: "pages:read"},
				{Name: "pages:create"},
			},
		},
		{
			Name: "editor",
			Permissions: []models.Permission{
				{Name: "pages:read"},
				{Name: "pages:delete"},
			},
		},
	}

	perms := ExtractUniquePermissions(roles)
	if len(perms) != 3 {
		t.Fatalf("expected 3 unique permissions, got %d: %v", len(perms), perms)
	}
}

package iam

import (
	"rbac-apply/models"
	"sync"

	"gorm.io/gorm"
)

// PermissionCacheStore adalah kontrak cache agar implementasi (In-Memory, Redis, dll.)
// dapat dibongkar-pasang tanpa mengubah kode middleware maupun handler.
type PermissionCacheStore interface {
	Get(userID uint) ([]string, bool)
	Set(userID uint, perms []string)
	InvalidateUser(userID uint)
	InvalidateAll()
}

// InMemoryPermissionCache menyimpan mapping userID -> daftar permission di RAM secara thread-safe.
type InMemoryPermissionCache struct {
	mu   sync.RWMutex
	data map[uint][]string
}

// NewInMemoryPermissionCache membuat instance cache in-memory baru.
func NewInMemoryPermissionCache() *InMemoryPermissionCache {
	return &InMemoryPermissionCache{
		data: make(map[uint][]string),
	}
}

// Cache adalah store aktif yang dipakai aplikasi; dapat diganti (misal ke Redis) saat startup.
var Cache PermissionCacheStore = NewInMemoryPermissionCache()

// Get mengambil daftar permission user dari cache.
func (c *InMemoryPermissionCache) Get(userID uint) ([]string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	perms, ok := c.data[userID]
	return perms, ok
}

// Set menyimpan daftar permission user ke cache.
func (c *InMemoryPermissionCache) Set(userID uint, perms []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[userID] = perms
}

// InvalidateUser menghapus cache milik satu user (dipanggil saat role user diubah).
func (c *InMemoryPermissionCache) InvalidateUser(userID uint) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, userID)
}

// InvalidateAll mengosongkan seluruh cache (dipanggil saat permission milik suatu role diubah).
func (c *InMemoryPermissionCache) InvalidateAll() {
	c.mu.Lock()
	defer c.mu.Unlock()
	clear(c.data)
}

// ExtractUniquePermissions mengumpulkan permission unik dari seluruh role milik user.
func ExtractUniquePermissions(roles []models.Role) []string {
	seen := make(map[string]struct{})
	var perms []string
	for _, role := range roles {
		for _, perm := range role.Permissions {
			if _, exists := seen[perm.Name]; !exists {
				seen[perm.Name] = struct{}{}
				perms = append(perms, perm.Name)
			}
		}
	}
	return perms
}

// GetUserPermissions mengambil permission efektif user dari cache, atau dari DB jika cache miss.
func GetUserPermissions(db *gorm.DB, userID uint) ([]string, error) {
	if perms, ok := Cache.Get(userID); ok {
		return perms, nil
	}

	var user models.User
	if err := db.Preload("Roles.Permissions").First(&user, userID).Error; err != nil {
		return nil, err
	}

	perms := ExtractUniquePermissions(user.Roles)
	Cache.Set(userID, perms)
	return perms, nil
}

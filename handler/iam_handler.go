package handler

import (
	"errors"
	"net/http"
	"rbac-apply/config"
	"rbac-apply/iam"
	"rbac-apply/models"

	"github.com/gin-gonic/gin"
)

type CreatePermissionRequest struct {
	Name        string `json:"name" binding:"required" example:"pages:update"`
	Description string `json:"description" example:"Mengubah halaman"`
}

type UpdatePermissionRequest struct {
	Name        string `json:"name" binding:"required" example:"pages:update"`
	Description string `json:"description" example:"Mengubah konten halaman"`
}

type CreateRoleRequest struct {
	Name        string   `json:"name" binding:"required" example:"editor"`
	Permissions []string `json:"permissions" example:"pages:read,pages:create"`
}

type UpdateRoleRequest struct {
	Name string `json:"name" binding:"required" example:"senior_editor"`
}

type UpdateRolePermissionsRequest struct {
	Permissions []string `json:"permissions" binding:"required" example:"pages:read,pages:create,pages:delete"`
}

type CreateUserRequest struct {
	Username string   `json:"username" binding:"required" example:"siti_editor"`
	Password string   `json:"password" binding:"required" example:"rahasia123"`
	Roles    []string `json:"roles" example:"user"`
}

type UpdateUserRolesRequest struct {
	Roles []string `json:"roles" binding:"required" example:"editor"`
}

func findPermissionsByNames(names []string) ([]models.Permission, error) {
	if len(names) == 0 {
		return nil, nil
	}
	var perms []models.Permission
	if err := config.DB.Where("name IN ?", names).Find(&perms).Error; err != nil {
		return nil, err
	}
	if len(perms) != len(names) {
		return nil, errors.New("sebagian nama permission tidak ditemukan")
	}
	return perms, nil
}

func findRolesByNames(names []string) ([]models.Role, error) {
	if len(names) == 0 {
		return nil, nil
	}
	var roles []models.Role
	if err := config.DB.Where("name IN ?", names).Find(&roles).Error; err != nil {
		return nil, err
	}
	if len(roles) != len(names) {
		return nil, errors.New("sebagian nama role tidak ditemukan")
	}
	return roles, nil
}

// @Summary     Cek Permission User Saat Ini
// @Description Mengembalikan informasi user yang sedang login beserta daftar role dan permission efektifnya.
// @Tags        IAM
// @Produce     json
// @Security    BearerAuth
// @Success     200 {object} map[string]interface{} "Berhasil mengambil permission user"
// @Failure     401 {object} map[string]interface{} "Unauthorized"
// @Router      /iam/me [get]
func GetMyPermissions(c *gin.Context) {
	userIDVal, _ := c.Get("user_id")
	username, _ := c.Get("username")
	roles, _ := c.Get("roles")

	userID, ok := userIDVal.(uint)
	if !ok || userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID tidak valid"})
		return
	}

	perms, err := iam.GetUserPermissions(config.DB, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat permission user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":     userID,
		"username":    username,
		"roles":       roles,
		"permissions": perms,
	})
}

// @Summary     List Semua Permission
// @Description Menampilkan seluruh permission yang tersedia di sistem. Membutuhkan permission "iam:read".
// @Tags        IAM
// @Produce     json
// @Security    BearerAuth
// @Success     200 {object} map[string]interface{} "Daftar permission"
// @Failure     403 {object} map[string]interface{} "Forbidden"
// @Router      /iam/permissions [get]
func ListPermissions(c *gin.Context) {
	var permissions []models.Permission
	if err := config.DB.Order("id asc").Find(&permissions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data permission"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"permissions": permissions})
}

// @Summary     Buat Permission Baru
// @Description Menambahkan permission baru ke sistem. Membutuhkan permission "iam:manage".
// @Tags        IAM
// @Accept      json
// @Produce     json
// @Param       request body CreatePermissionRequest true "Payload Permission Baru"
// @Security    BearerAuth
// @Success     201 {object} map[string]interface{} "Permission berhasil dibuat"
// @Failure     400 {object} map[string]interface{} "Bad Request"
// @Failure     403 {object} map[string]interface{} "Forbidden"
// @Router      /iam/permissions [post]
func CreatePermission(c *gin.Context) {
	var req CreatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format payload tidak valid"})
		return
	}

	perm := models.Permission{
		Name:        req.Name,
		Description: req.Description,
	}
	if err := config.DB.Create(&perm).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal membuat permission (mungkin sudah ada)"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"permission": perm})
}

// @Summary     Ubah Permission
// @Description Memperbarui nama atau deskripsi permission lalu meng-invalidate cache. Membutuhkan permission "iam:manage".
// @Tags        IAM
// @Accept      json
// @Produce     json
// @Param       id      path int                     true "Permission ID"
// @Param       request body UpdatePermissionRequest true "Payload Update Permission"
// @Security    BearerAuth
// @Success     200 {object} map[string]interface{} "Permission berhasil diperbarui"
// @Failure     400 {object} map[string]interface{} "Bad Request"
// @Failure     403 {object} map[string]interface{} "Forbidden"
// @Failure     404 {object} map[string]interface{} "Permission tidak ditemukan"
// @Router      /iam/permissions/{id} [put]
func UpdatePermission(c *gin.Context) {
	permID := c.Param("id")
	var req UpdatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format payload tidak valid"})
		return
	}

	var perm models.Permission
	if err := config.DB.First(&perm, permID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Permission tidak ditemukan"})
		return
	}

	perm.Name = req.Name
	perm.Description = req.Description
	if err := config.DB.Save(&perm).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui permission (nama mungkin sudah dipakai)"})
		return
	}

	iam.Cache.InvalidateAll()
	c.JSON(http.StatusOK, gin.H{"permission": perm})
}

// @Summary     Hapus Permission
// @Description Menghapus permission beserta relasinya pada role lalu meng-invalidate cache. Membutuhkan permission "iam:manage".
// @Tags        IAM
// @Produce     json
// @Param       id path int true "Permission ID"
// @Security    BearerAuth
// @Success     200 {object} map[string]interface{} "Permission berhasil dihapus"
// @Failure     403 {object} map[string]interface{} "Forbidden"
// @Failure     404 {object} map[string]interface{} "Permission tidak ditemukan"
// @Router      /iam/permissions/{id} [delete]
func DeletePermission(c *gin.Context) {
	permID := c.Param("id")
	var perm models.Permission
	if err := config.DB.First(&perm, permID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Permission tidak ditemukan"})
		return
	}

	// Bersihkan relasi di join table role_permissions sebelum menghapus
	if err := config.DB.Exec("DELETE FROM role_permissions WHERE permission_id = ?", perm.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membersihkan relasi permission"})
		return
	}
	if err := config.DB.Delete(&perm).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus permission"})
		return
	}

	iam.Cache.InvalidateAll()
	c.JSON(http.StatusOK, gin.H{"message": "Permission berhasil dihapus"})
}

// @Summary     List Semua Role
// @Description Menampilkan seluruh role beserta daftar permission-nya. Membutuhkan permission "iam:read".
// @Tags        IAM
// @Produce     json
// @Security    BearerAuth
// @Success     200 {object} map[string]interface{} "Daftar role"
// @Failure     403 {object} map[string]interface{} "Forbidden"
// @Router      /iam/roles [get]
func ListRoles(c *gin.Context) {
	var roles []models.Role
	if err := config.DB.Preload("Permissions").Order("id asc").Find(&roles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data role"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"roles": roles})
}

// @Summary     Buat Role Baru
// @Description Membuat role baru dan langsung menetapkan permission-nya. Membutuhkan permission "iam:manage".
// @Tags        IAM
// @Accept      json
// @Produce     json
// @Param       request body CreateRoleRequest true "Payload Role Baru"
// @Security    BearerAuth
// @Success     201 {object} map[string]interface{} "Role berhasil dibuat"
// @Failure     400 {object} map[string]interface{} "Bad Request"
// @Failure     403 {object} map[string]interface{} "Forbidden"
// @Router      /iam/roles [post]
func CreateRole(c *gin.Context) {
	var req CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format payload tidak valid"})
		return
	}

	perms, err := findPermissionsByNames(req.Permissions)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	role := models.Role{
		Name:        req.Name,
		Permissions: perms,
	}
	if err := config.DB.Create(&role).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal membuat role (mungkin sudah ada)"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"role": role})
}

// @Summary     Ubah Nama Role
// @Description Memperbarui nama role. Membutuhkan permission "iam:manage".
// @Tags        IAM
// @Accept      json
// @Produce     json
// @Param       id      path int               true "Role ID"
// @Param       request body UpdateRoleRequest true "Payload Update Role"
// @Security    BearerAuth
// @Success     200 {object} map[string]interface{} "Role berhasil diperbarui"
// @Failure     400 {object} map[string]interface{} "Bad Request"
// @Failure     403 {object} map[string]interface{} "Forbidden"
// @Failure     404 {object} map[string]interface{} "Role tidak ditemukan"
// @Router      /iam/roles/{id} [put]
func UpdateRole(c *gin.Context) {
	roleID := c.Param("id")
	var req UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format payload tidak valid"})
		return
	}

	var role models.Role
	if err := config.DB.First(&role, roleID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Role tidak ditemukan"})
		return
	}

	role.Name = req.Name
	if err := config.DB.Save(&role).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui role (nama mungkin sudah dipakai)"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"role": role})
}

// @Summary     Hapus Role
// @Description Menghapus role beserta relasinya pada user dan permission lalu meng-invalidate cache. Membutuhkan permission "iam:manage".
// @Tags        IAM
// @Produce     json
// @Param       id path int true "Role ID"
// @Security    BearerAuth
// @Success     200 {object} map[string]interface{} "Role berhasil dihapus"
// @Failure     403 {object} map[string]interface{} "Forbidden"
// @Failure     404 {object} map[string]interface{} "Role tidak ditemukan"
// @Router      /iam/roles/{id} [delete]
func DeleteRole(c *gin.Context) {
	roleID := c.Param("id")
	var role models.Role
	if err := config.DB.First(&role, roleID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Role tidak ditemukan"})
		return
	}

	if err := config.DB.Model(&role).Association("Permissions").Clear(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membersihkan relasi permission role"})
		return
	}
	if err := config.DB.Exec("DELETE FROM user_roles WHERE role_id = ?", role.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membersihkan relasi user role"})
		return
	}
	if err := config.DB.Delete(&role).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus role"})
		return
	}

	iam.Cache.InvalidateAll()
	c.JSON(http.StatusOK, gin.H{"message": "Role berhasil dihapus"})
}

// @Summary     Ubah Permission Milik Role
// @Description Mengganti daftar permission pada suatu role lalu meng-invalidate permission cache. Membutuhkan permission "iam:manage".
// @Tags        IAM
// @Accept      json
// @Produce     json
// @Param       id      path int                          true "Role ID"
// @Param       request body UpdateRolePermissionsRequest true "Daftar nama permission"
// @Security    BearerAuth
// @Success     200 {object} map[string]interface{} "Permission role berhasil diperbarui"
// @Failure     400 {object} map[string]interface{} "Bad Request"
// @Failure     403 {object} map[string]interface{} "Forbidden"
// @Failure     404 {object} map[string]interface{} "Role tidak ditemukan"
// @Router      /iam/roles/{id}/permissions [put]
func UpdateRolePermissions(c *gin.Context) {
	roleID := c.Param("id")
	var req UpdateRolePermissionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format payload tidak valid"})
		return
	}

	var role models.Role
	if err := config.DB.First(&role, roleID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Role tidak ditemukan"})
		return
	}

	perms, err := findPermissionsByNames(req.Permissions)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := config.DB.Model(&role).Association("Permissions").Replace(perms); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui permission role"})
		return
	}

	// Invalidate seluruh cache karena banyak user bisa memiliki role ini
	iam.Cache.InvalidateAll()

	role.Permissions = perms
	c.JSON(http.StatusOK, gin.H{
		"message": "Permission role berhasil diperbarui",
		"role":    role,
	})
}

// @Summary     List Semua User
// @Description Menampilkan daftar user beserta role dan permission-nya. Membutuhkan permission "iam:read".
// @Tags        IAM
// @Produce     json
// @Security    BearerAuth
// @Success     200 {object} map[string]interface{} "Daftar user"
// @Failure     403 {object} map[string]interface{} "Forbidden"
// @Router      /iam/users [get]
func ListUsers(c *gin.Context) {
	var users []models.User
	if err := config.DB.Preload("Roles.Permissions").Order("id asc").Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data user"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": users})
}

// @Summary     Buat User Baru
// @Description Membuat user baru dengan password ter-hash bcrypt dan menetapkan role awalnya. Membutuhkan permission "iam:manage".
// @Tags        IAM
// @Accept      json
// @Produce     json
// @Param       request body CreateUserRequest true "Payload User Baru"
// @Security    BearerAuth
// @Success     201 {object} map[string]interface{} "User berhasil dibuat"
// @Failure     400 {object} map[string]interface{} "Bad Request"
// @Failure     403 {object} map[string]interface{} "Forbidden"
// @Router      /iam/users [post]
func CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format payload tidak valid"})
		return
	}

	roles, err := findRolesByNames(req.Roles)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashedPassword, err := iam.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengenkripsi password"})
		return
	}

	user := models.User{
		Username: req.Username,
		Password: hashedPassword,
		Roles:    roles,
	}
	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal membuat user (username mungkin sudah dipakai)"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"user": user})
}

// @Summary     Hapus User
// @Description Menghapus user beserta relasi role-nya dan meng-invalidate cache user tersebut. Membutuhkan permission "iam:manage".
// @Tags        IAM
// @Produce     json
// @Param       id path int true "User ID"
// @Security    BearerAuth
// @Success     200 {object} map[string]interface{} "User berhasil dihapus"
// @Failure     403 {object} map[string]interface{} "Forbidden"
// @Failure     404 {object} map[string]interface{} "User tidak ditemukan"
// @Router      /iam/users/{id} [delete]
func DeleteUser(c *gin.Context) {
	userID := c.Param("id")
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User tidak ditemukan"})
		return
	}

	if err := config.DB.Model(&user).Association("Roles").Clear(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membersihkan relasi role user"})
		return
	}
	if err := config.DB.Delete(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus user"})
		return
	}

	iam.Cache.InvalidateUser(user.ID)
	c.JSON(http.StatusOK, gin.H{"message": "User berhasil dihapus"})
}

// @Summary     Ubah Role Milik User
// @Description Mengganti daftar role milik user tertentu lalu meng-invalidate cache user tersebut. Membutuhkan permission "iam:manage".
// @Tags        IAM
// @Accept      json
// @Produce     json
// @Param       id      path int                    true "User ID"
// @Param       request body UpdateUserRolesRequest true "Daftar nama role"
// @Security    BearerAuth
// @Success     200 {object} map[string]interface{} "Role user berhasil diperbarui"
// @Failure     400 {object} map[string]interface{} "Bad Request"
// @Failure     403 {object} map[string]interface{} "Forbidden"
// @Failure     404 {object} map[string]interface{} "User tidak ditemukan"
// @Router      /iam/users/{id}/roles [put]
func UpdateUserRoles(c *gin.Context) {
	userID := c.Param("id")
	var req UpdateUserRolesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format payload tidak valid"})
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User tidak ditemukan"})
		return
	}

	roles, err := findRolesByNames(req.Roles)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := config.DB.Model(&user).Association("Roles").Replace(roles); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui role user"})
		return
	}

	// Invalidate cache khusus user yang diubah
	iam.Cache.InvalidateUser(user.ID)

	user.Roles = roles
	c.JSON(http.StatusOK, gin.H{
		"message": "Role user berhasil diperbarui",
		"user":    user,
	})
}

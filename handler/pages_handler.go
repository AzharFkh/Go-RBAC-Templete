package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// @Summary     Akses Halaman Publik
// @Description Endpoint ini bisa diakses oleh siapa saja (guest) tanpa perlu token JWT.
// @Tags        Public
// @Produce     json
// @Success     200 {object} map[string]interface{} "Berhasil mendapatkan akses publik"
// @Router      /public/pages [get]
func GetPages(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "public access endpoint",
	})
}

// @Summary     Buat Halaman User
// @Description Endpoint ini membutuhkan token. Hanya user dengan role "user" atau "admin" yang diizinkan.
// @Tags        User
// @Produce     json
// @Security    BearerAuth
// @Success     200 {object} map[string]interface{} "Menampilkan pesan sukses beserta username"
// @Failure     401 {object} map[string]interface{} "Unauthorized - Token tidak valid/tidak ada"
// @Failure     403 {object} map[string]interface{} "Forbidden - Role tidak sesuai"
// @Router      /user/pages [post]
func CreatePages(c *gin.Context) {
	username, _ := c.Get("username")
	c.JSON(http.StatusOK, gin.H{
		"message": "dibuat oleh " + username.(string),
	})
}

// @Summary     Hapus Halaman (Khusus Admin)
// @Description Endpoint ini sangat sensitif. Hanya user dengan role "admin" yang diizinkan untuk menghapus data.
// @Tags        Admin
// @Produce     json
// @Param       id   path      string  true  "ID Artikel yang akan dihapus"
// @Security    BearerAuth
// @Success     200 {object} map[string]interface{} "Artikel berhasil dihapus"
// @Failure     401 {object} map[string]interface{} "Unauthorized"
// @Failure     403 {object} map[string]interface{} "Forbidden - Bukan Admin"
// @Router      /admin/pages/{id} [delete]
func DeletePages(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"message": "article dihapus oleh admin",
		"id":      id,
	})
}

// @Summary     Contoh Endpoint Read Terproteksi Permission
// @Description Contoh endpoint sederhana yang membutuhkan permission "pages:read".
// @Tags        Pages (Contoh Permission)
// @Produce     json
// @Security    BearerAuth
// @Success     200 {object} map[string]interface{} "Berhasil mengakses halaman terproteksi"
// @Failure     401 {object} map[string]interface{} "Unauthorized"
// @Failure     403 {object} map[string]interface{} "Forbidden - Tidak punya permission pages:read"
// @Router      /pages [get]
func GetProtectedPages(c *gin.Context) {
	username, _ := c.Get("username")
	perms, _ := c.Get("permissions")
	c.JSON(http.StatusOK, gin.H{
		"message":     "berhasil mengakses resource pages",
		"accessed_by": username,
		"permissions": perms,
	})
}

// @Summary     Contoh Endpoint Update (Logika OR Permission)
// @Description Contoh endpoint yang bisa diakses jika user punya permission "pages:update" ATAU "pages:create".
// @Tags        Pages (Contoh Permission)
// @Produce     json
// @Param       id path string true "ID Halaman"
// @Security    BearerAuth
// @Success     200 {object} map[string]interface{} "Halaman berhasil diperbarui"
// @Failure     401 {object} map[string]interface{} "Unauthorized"
// @Failure     403 {object} map[string]interface{} "Forbidden"
// @Router      /pages/{id} [put]
func UpdatePages(c *gin.Context) {
	id := c.Param("id")
	username, _ := c.Get("username")
	c.JSON(http.StatusOK, gin.H{
		"message":    "halaman diperbarui oleh " + username.(string),
		"id":         id,
		"checked_by": "PermissionAnyMiddleware(pages:update OR pages:create)",
	})
}

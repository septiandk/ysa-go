package dashboard

import (
	"errors"
	"io/fs"
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/septiandk/ysa-go/modules/auth"
	"github.com/septiandk/ysa-go/web"
	"golang.org/x/crypto/bcrypt"
)

type Handlers struct {
	svc   *auth.Service
	repo  *auth.Repository
	views fs.FS
}

func NewHandlers(svc *auth.Service, repo *auth.Repository) *Handlers {
	views, err := fs.Sub(web.ViewFiles, "views")
	if err != nil {
		log.Printf("Warning: could not load view files: %v", err)
	}
	return &Handlers{svc: svc, repo: repo, views: views}
}

// --- API Handlers ---

func (h *Handlers) HandleAPIStats(c *fiber.Ctx) error {
	ctx := c.Context()
	users, _ := h.repo.ListUsers(ctx)
	roles, _ := h.repo.ListRoles(ctx)
	perms, _ := h.repo.ListPermissions(ctx)
	return c.JSON(fiber.Map{
		"users_count":       len(users),
		"roles_count":       len(roles),
		"permissions_count": len(perms),
	})
}

func (h *Handlers) HandleAPIListUsers(c *fiber.Ctx) error {
	users, err := h.repo.ListUsers(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": true, "message": "Failed to list users"})
	}
	// Attach roles to each user
	type UserWithRoles struct {
		auth.User
		Roles []auth.Role `json:"roles"`
	}
	var result []UserWithRoles
	for _, u := range users {
		roles, _ := h.repo.GetUserRoles(c.Context(), u.ID)
		result = append(result, UserWithRoles{User: u, Roles: roles})
	}
	return c.JSON(result)
}

func (h *Handlers) HandleAPICreateUser(c *fiber.Ctx) error {
	var req auth.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": true, "message": "Invalid request"})
	}
	user, err := h.svc.Register(c.Context(), req)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": true, "message": err.Error()})
	}
	return c.Status(201).JSON(user)
}

func (h *Handlers) HandleAPIUpdateUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": true, "message": "Invalid ID"})
	}
	user, err := h.repo.GetUserByID(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": true, "message": "User not found"})
	}
	if err := c.BodyParser(user); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": true, "message": "Invalid request"})
	}
	user.ID = id
	if err := h.repo.UpdateUser(c.Context(), user); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": true, "message": "Update failed"})
	}
	return c.JSON(user)
}

func (h *Handlers) HandleAPIDeleteUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": true, "message": "Invalid ID"})
	}
	if err := h.repo.DeleteUser(c.Context(), id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": true, "message": "Delete failed"})
	}
	return c.JSON(fiber.Map{"message": "User deleted"})
}

func (h *Handlers) HandleAPIAssignRole(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": true, "message": "Invalid user ID"})
	}
	var body struct {
		RoleID string `json:"role_id"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": true, "message": "Invalid request"})
	}
	roleID, err := uuid.Parse(body.RoleID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": true, "message": "Invalid role ID"})
	}
	if err := h.repo.AssignRole(c.Context(), userID, roleID); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": true, "message": "Failed to assign role"})
	}
	return c.JSON(fiber.Map{"message": "Role assigned"})
}

func (h *Handlers) HandleAPIRevokeRole(c *fiber.Ctx) error {
	userID, _ := uuid.Parse(c.Params("id"))
	roleID, _ := uuid.Parse(c.Params("roleId"))
	if err := h.repo.RevokeRole(c.Context(), userID, roleID); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": true, "message": "Failed to revoke role"})
	}
	return c.JSON(fiber.Map{"message": "Role revoked"})
}

func (h *Handlers) HandleAPIListRoles(c *fiber.Ctx) error {
	roles, err := h.repo.ListRoles(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": true, "message": "Failed to list roles"})
	}
	for i, r := range roles {
		perms, _ := h.repo.GetRolePermissions(c.Context(), r.ID)
		roles[i].Permissions = perms
	}
	return c.JSON(roles)
}

func (h *Handlers) HandleAPICreateRole(c *fiber.Ctx) error {
	var role auth.Role
	if err := c.BodyParser(&role); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": true, "message": "Invalid request"})
	}
	if err := h.repo.CreateRole(c.Context(), &role); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": true, "message": "Failed to create role"})
	}
	return c.Status(201).JSON(role)
}

func (h *Handlers) HandleAPIUpdateRole(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": true, "message": "Invalid ID"})
	}
	var role auth.Role
	if err := c.BodyParser(&role); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": true, "message": "Invalid request"})
	}
	role.ID = id
	if err := h.repo.UpdateRole(c.Context(), &role); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": true, "message": "Update failed"})
	}
	return c.JSON(role)
}

func (h *Handlers) HandleAPIDeleteRole(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	if err := h.repo.DeleteRole(c.Context(), id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": true, "message": "Delete failed"})
	}
	return c.JSON(fiber.Map{"message": "Role deleted"})
}

func (h *Handlers) HandleAPIAssignPermission(c *fiber.Ctx) error {
	roleID, _ := uuid.Parse(c.Params("id"))
	var body struct {
		PermissionID string `json:"permission_id"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": true, "message": "Invalid request"})
	}
	permID, _ := uuid.Parse(body.PermissionID)
	if err := h.repo.AssignPermission(c.Context(), roleID, permID); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": true, "message": "Failed to assign permission"})
	}
	return c.JSON(fiber.Map{"message": "Permission assigned"})
}

func (h *Handlers) HandleAPIRevokePermission(c *fiber.Ctx) error {
	roleID, _ := uuid.Parse(c.Params("id"))
	permID, _ := uuid.Parse(c.Params("permId"))
	if err := h.repo.RevokePermission(c.Context(), roleID, permID); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": true, "message": "Failed to revoke permission"})
	}
	return c.JSON(fiber.Map{"message": "Permission revoked"})
}

func (h *Handlers) HandleAPIListPermissions(c *fiber.Ctx) error {
	perms, err := h.repo.ListPermissions(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": true, "message": "Failed to list permissions"})
	}
	return c.JSON(perms)
}

func (h *Handlers) HandleAPICreatePermission(c *fiber.Ctx) error {
	var perm auth.Permission
	if err := c.BodyParser(&perm); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": true, "message": "Invalid request"})
	}
	if err := h.repo.CreatePermission(c.Context(), &perm); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": true, "message": "Failed to create permission"})
	}
	return c.Status(201).JSON(perm)
}

func (h *Handlers) HandleAPIUpdatePermission(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	var perm auth.Permission
	if err := c.BodyParser(&perm); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": true, "message": "Invalid request"})
	}
	perm.ID = id
	if err := h.repo.UpdatePermission(c.Context(), &perm); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": true, "message": "Update failed"})
	}
	return c.JSON(perm)
}

func (h *Handlers) HandleAPIDeletePermission(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	if err := h.repo.DeletePermission(c.Context(), id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": true, "message": "Delete failed"})
	}
	return c.JSON(fiber.Map{"message": "Permission deleted"})
}

// --- Web Page Handlers ---

func (h *Handlers) HandleDashboardPage(c *fiber.Ctx) error {
	ctx := c.Context()
	userID, _ := c.Locals("userID").(uuid.UUID)
	user, _ := h.svc.GetUserByID(ctx, userID)
	users, _ := h.repo.ListUsers(ctx)
	roles, _ := h.repo.ListRoles(ctx)
	perms, _ := h.repo.ListPermissions(ctx)

	return h.render(c, "dashboard/index.html", fiber.Map{
		"Title":      "Dashboard",
		"User":       user,
		"UsersCount": len(users),
		"RolesCount": len(roles),
		"PermsCount": len(perms),
		"Active":     "dashboard",
	})
}

func (h *Handlers) HandleUsersPage(c *fiber.Ctx) error {
	ctx := c.Context()
	userID, _ := c.Locals("userID").(uuid.UUID)
	currentUser, _ := h.svc.GetUserByID(ctx, userID)
	users, _ := h.repo.ListUsers(ctx)
	roles, _ := h.repo.ListRoles(ctx)

	type UserWithRoles struct {
		auth.User
		Roles []auth.Role
	}
	var usersWithRoles []UserWithRoles
	for _, u := range users {
		uRoles, _ := h.repo.GetUserRoles(ctx, u.ID)
		usersWithRoles = append(usersWithRoles, UserWithRoles{User: u, Roles: uRoles})
	}

	return h.render(c, "dashboard/users.html", fiber.Map{
		"Title":  "User Management",
		"User":   currentUser,
		"Users":  usersWithRoles,
		"Roles":  roles,
		"Active": "users",
		"Flash":  c.Query("flash"),
		"Error":  c.Query("error"),
	})
}

func (h *Handlers) HandleCreateUserSubmit(c *fiber.Ctx) error {
	req := auth.RegisterRequest{
		Name:     c.FormValue("name"),
		Email:    c.FormValue("email"),
		Password: c.FormValue("password"),
	}
	_, err := h.svc.Register(c.Context(), req)
	if err != nil {
		return c.Redirect("/dashboard/users?error=" + err.Error())
	}
	return c.Redirect("/dashboard/users?flash=User+created+successfully")
}

func (h *Handlers) HandleUpdateUserSubmit(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	user, err := h.repo.GetUserByID(c.Context(), id)
	if err != nil {
		return c.Redirect("/dashboard/users?error=User+not+found")
	}
	user.Name = c.FormValue("name")
	user.Email = c.FormValue("email")
	user.IsActive = c.FormValue("is_active") == "on"

	if err := h.repo.UpdateUser(c.Context(), user); err != nil {
		return c.Redirect("/dashboard/users?error=Update+failed")
	}

	// Update password if provided
	if pw := c.FormValue("password"); pw != "" {
		hash, _ := bcrypt.GenerateFromPassword([]byte(pw), 10)
		_ = h.repo.UpdateUserPassword(c.Context(), id, string(hash))
	}

	return c.Redirect("/dashboard/users?flash=User+updated+successfully")
}

func (h *Handlers) HandleDeleteUserSubmit(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	if err := h.repo.DeleteUser(c.Context(), id); err != nil {
		return c.Redirect("/dashboard/users?error=Delete+failed")
	}
	return c.Redirect("/dashboard/users?flash=User+deleted+successfully")
}

func (h *Handlers) HandleAssignRoleSubmit(c *fiber.Ctx) error {
	userID, _ := uuid.Parse(c.Params("id"))
	roleID, _ := uuid.Parse(c.FormValue("role_id"))
	if err := h.repo.AssignRole(c.Context(), userID, roleID); err != nil {
		return c.Redirect("/dashboard/users?error=Failed+to+assign+role")
	}
	return c.Redirect("/dashboard/users?flash=Role+assigned+successfully")
}

func (h *Handlers) HandleRolesPage(c *fiber.Ctx) error {
	ctx := c.Context()
	userID, _ := c.Locals("userID").(uuid.UUID)
	currentUser, _ := h.svc.GetUserByID(ctx, userID)
	roles, _ := h.repo.ListRoles(ctx)
	allPerms, _ := h.repo.ListPermissions(ctx)

	type RoleWithPerms struct {
		auth.Role
		Permissions []auth.Permission
	}
	var rolesWithPerms []RoleWithPerms
	for _, r := range roles {
		perms, _ := h.repo.GetRolePermissions(ctx, r.ID)
		rolesWithPerms = append(rolesWithPerms, RoleWithPerms{Role: r, Permissions: perms})
	}

	return h.render(c, "dashboard/roles.html", fiber.Map{
		"Title":          "Role Management",
		"User":           currentUser,
		"Roles":          rolesWithPerms,
		"AllPermissions": allPerms,
		"Active":         "roles",
		"Flash":          c.Query("flash"),
		"Error":          c.Query("error"),
	})
}

func (h *Handlers) HandleCreateRoleSubmit(c *fiber.Ctx) error {
	role := &auth.Role{
		Name:        c.FormValue("name"),
		Description: c.FormValue("description"),
	}
	if err := h.repo.CreateRole(c.Context(), role); err != nil {
		return c.Redirect("/dashboard/roles?error=Failed+to+create+role")
	}
	return c.Redirect("/dashboard/roles?flash=Role+created+successfully")
}

func (h *Handlers) HandleUpdateRoleSubmit(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	role := &auth.Role{
		ID:          id,
		Name:        c.FormValue("name"),
		Description: c.FormValue("description"),
	}
	if err := h.repo.UpdateRole(c.Context(), role); err != nil {
		return c.Redirect("/dashboard/roles?error=Failed+to+update+role")
	}
	return c.Redirect("/dashboard/roles?flash=Role+updated+successfully")
}

func (h *Handlers) HandleDeleteRoleSubmit(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	if err := h.repo.DeleteRole(c.Context(), id); err != nil {
		return c.Redirect("/dashboard/roles?error=Failed+to+delete+role")
	}
	return c.Redirect("/dashboard/roles?flash=Role+deleted+successfully")
}

func (h *Handlers) HandleSyncPermissionsSubmit(c *fiber.Ctx) error {
	roleID, _ := uuid.Parse(c.Params("id"))

	// Get all permissions to compare
	allPerms, _ := h.repo.ListPermissions(c.Context())

	// Get the submitted permission IDs from form checkboxes
	form, err := c.MultipartForm()
	if err != nil {
		// Try URL-encoded form
		selectedPerms := make(map[uuid.UUID]bool)
		for _, p := range allPerms {
			if c.FormValue("perm_"+p.ID.String()) == "on" {
				selectedPerms[p.ID] = true
			}
		}
		// Sync: remove all then add selected
		for _, p := range allPerms {
			_ = h.repo.RevokePermission(c.Context(), roleID, p.ID)
		}
		for permID := range selectedPerms {
			_ = h.repo.AssignPermission(c.Context(), roleID, permID)
		}
		return c.Redirect("/dashboard/roles?flash=Permissions+updated+successfully")
	}
	_ = form

	selectedPerms := make(map[uuid.UUID]bool)
	for _, p := range allPerms {
		if c.FormValue("perm_"+p.ID.String()) == "on" {
			selectedPerms[p.ID] = true
		}
	}
	for _, p := range allPerms {
		_ = h.repo.RevokePermission(c.Context(), roleID, p.ID)
	}
	for permID := range selectedPerms {
		_ = h.repo.AssignPermission(c.Context(), roleID, permID)
	}
	return c.Redirect("/dashboard/roles?flash=Permissions+updated+successfully")
}

func (h *Handlers) HandlePermissionsPage(c *fiber.Ctx) error {
	ctx := c.Context()
	userID, _ := c.Locals("userID").(uuid.UUID)
	currentUser, _ := h.svc.GetUserByID(ctx, userID)
	perms, _ := h.repo.ListPermissions(ctx)

	return h.render(c, "dashboard/permissions.html", fiber.Map{
		"Title":       "Permission Management",
		"User":        currentUser,
		"Permissions": perms,
		"Active":      "permissions",
		"Flash":       c.Query("flash"),
		"Error":       c.Query("error"),
	})
}

func (h *Handlers) HandleCreatePermissionSubmit(c *fiber.Ctx) error {
	perm := &auth.Permission{
		Name:        c.FormValue("name"),
		Description: c.FormValue("description"),
	}
	if err := h.repo.CreatePermission(c.Context(), perm); err != nil {
		return c.Redirect("/dashboard/permissions?error=Failed+to+create+permission")
	}
	return c.Redirect("/dashboard/permissions?flash=Permission+created+successfully")
}

func (h *Handlers) HandleUpdatePermissionSubmit(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	perm := &auth.Permission{
		ID:          id,
		Name:        c.FormValue("name"),
		Description: c.FormValue("description"),
	}
	if err := h.repo.UpdatePermission(c.Context(), perm); err != nil {
		return c.Redirect("/dashboard/permissions?error=Failed+to+update+permission")
	}
	return c.Redirect("/dashboard/permissions?flash=Permission+updated+successfully")
}

func (h *Handlers) HandleDeletePermissionSubmit(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	if err := h.repo.DeletePermission(c.Context(), id); err != nil {
		return c.Redirect("/dashboard/permissions?error=Failed+to+delete+permission")
	}
	return c.Redirect("/dashboard/permissions?flash=Permission+deleted+successfully")
}

// render renders an HTML template
func (h *Handlers) render(c *fiber.Ctx, tmplName string, data fiber.Map) error {
	if h.views == nil {
		return c.Status(500).SendString("Views not loaded")
	}

	layoutBytes, _ := fs.ReadFile(h.views, "layouts/base.html")
	tmplBytes, err := fs.ReadFile(h.views, tmplName)
	if err != nil {
		return c.Status(500).SendString("Template not found: " + tmplName)
	}

	result, err := renderTemplate(string(layoutBytes), string(tmplBytes), data)
	if err != nil {
		return c.Status(500).SendString("Template error: " + err.Error())
	}

	c.Set("Content-Type", "text/html; charset=utf-8")
	return c.Status(http.StatusOK).SendString(result)
}

// Suppress unused import warnings
var _ = errors.Is
var _ = pgx.ErrNoRows

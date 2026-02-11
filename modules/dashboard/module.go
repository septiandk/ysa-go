package dashboard

import (
	"github.com/gofiber/fiber/v2"
	"github.com/septiandk/ysa-go/internal/types"
	"github.com/septiandk/ysa-go/modules/auth"
)

// DashboardModule implements the Module interface
type DashboardModule struct{}

func New() *DashboardModule { return &DashboardModule{} }

func (m *DashboardModule) Name() string { return "ysa-dashboard" }
func (m *DashboardModule) Description() string {
	return "Admin Dashboard — User, Role & Permission Management"
}
func (m *DashboardModule) Dependencies() []string { return []string{"ysa-auth"} }
func (m *DashboardModule) Priority() int          { return 20 }
func (m *DashboardModule) MigrationsDir() string  { return "modules/dashboard/migrations" }

func (m *DashboardModule) Routes(app *fiber.App, deps *types.Dependencies) {
	repo := auth.NewRepository(deps.DB)
	svc := auth.NewService(repo, deps.Config.Auth.JWTSecret, deps.Config.Auth.JWTExpiry, deps.Config.Auth.BcryptCost)
	handlers := NewHandlers(svc, repo)

	// API routes (protected)
	api := app.Group("/api/dashboard", auth.JWTMiddleware(svc))
	api.Get("/stats", handlers.HandleAPIStats)

	apiUsers := api.Group("/users")
	apiUsers.Get("/", handlers.HandleAPIListUsers)
	apiUsers.Post("/", handlers.HandleAPICreateUser)
	apiUsers.Put("/:id", handlers.HandleAPIUpdateUser)
	apiUsers.Delete("/:id", handlers.HandleAPIDeleteUser)
	apiUsers.Post("/:id/roles", handlers.HandleAPIAssignRole)
	apiUsers.Delete("/:id/roles/:roleId", handlers.HandleAPIRevokeRole)

	apiRoles := api.Group("/roles")
	apiRoles.Get("/", handlers.HandleAPIListRoles)
	apiRoles.Post("/", handlers.HandleAPICreateRole)
	apiRoles.Put("/:id", handlers.HandleAPIUpdateRole)
	apiRoles.Delete("/:id", handlers.HandleAPIDeleteRole)
	apiRoles.Post("/:id/permissions", handlers.HandleAPIAssignPermission)
	apiRoles.Delete("/:id/permissions/:permId", handlers.HandleAPIRevokePermission)

	apiPerms := api.Group("/permissions")
	apiPerms.Get("/", handlers.HandleAPIListPermissions)
	apiPerms.Post("/", handlers.HandleAPICreatePermission)
	apiPerms.Put("/:id", handlers.HandleAPIUpdatePermission)
	apiPerms.Delete("/:id", handlers.HandleAPIDeletePermission)

	// Web routes (protected)
	web := app.Group("/dashboard", auth.JWTMiddleware(svc))
	web.Get("/", handlers.HandleDashboardPage)
	web.Get("/users", handlers.HandleUsersPage)
	web.Post("/users/create", handlers.HandleCreateUserSubmit)
	web.Post("/users/:id/update", handlers.HandleUpdateUserSubmit)
	web.Post("/users/:id/delete", handlers.HandleDeleteUserSubmit)
	web.Post("/users/:id/roles", handlers.HandleAssignRoleSubmit)
	web.Get("/roles", handlers.HandleRolesPage)
	web.Post("/roles/create", handlers.HandleCreateRoleSubmit)
	web.Post("/roles/:id/update", handlers.HandleUpdateRoleSubmit)
	web.Post("/roles/:id/delete", handlers.HandleDeleteRoleSubmit)
	web.Post("/roles/:id/permissions", handlers.HandleSyncPermissionsSubmit)
	web.Get("/permissions", handlers.HandlePermissionsPage)
	web.Post("/permissions/create", handlers.HandleCreatePermissionSubmit)
	web.Post("/permissions/:id/update", handlers.HandleUpdatePermissionSubmit)
	web.Post("/permissions/:id/delete", handlers.HandleDeletePermissionSubmit)
}

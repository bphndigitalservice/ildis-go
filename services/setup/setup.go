package setup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spatie/laravel-permission-go"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/services/institution"
	"app/services/migration"
)

var ErrAlreadyInitialized = errors.New("setup: application is already initialized")

const setupAdvisoryLockID int64 = 748291042

var adminUsernamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

type InputError struct {
	Field   string
	Message string
}

func (e *InputError) Error() string {
	return e.Message
}

func invalidInput(field, message string) error {
	return &InputError{Field: field, Message: message}
}

type FileSyncError struct {
	Err error
}

func (e *FileSyncError) Error() string {
	return "legacy file sync failed; retry with ildis:migrate-files: " + e.Err.Error()
}

func (e *FileSyncError) Unwrap() error {
	return e.Err
}

var initializedCache atomic.Bool

type FreshInput struct {
	Name             string
	Username         string
	Email            string
	Password         string
	MemberType       string
	InstitutionName  string
	Address          string
	Phone            string
	InstitutionEmail string
	Website          string
}

type MySQLConfig struct {
	Host     string
	Port     int
	Database string
	Username string
	Password string
}

type MySQLSummary struct {
	UsersCount              int    `json:"users_count"`
	DocumentsCount          int    `json:"documents_count"`
	DetectedInstitutionName string `json:"detected_institution_name"`
}

type MigrationInput struct {
	MySQL                     MySQLConfig
	LegacyFilesPath           string
	MemberType                string
	InstitutionName           string
	CreateAdmin               bool
	AdminName                 string
	AdminUsername             string
	AdminEmail                string
	AdminPassword             string
	AdminPasswordConfirmation string
}

func ResetCache() {
	initializedCache.Store(false)
}

func IsInitialized(ctx context.Context) (bool, error) {
	if cfg := config.From(ctx); cfg == nil || cfg.App.Env != "testing" {
		if initializedCache.Load() {
			return true, nil
		}
	}

	count, err := model.Query[models.User]().Count(ctx)
	if err != nil {
		return false, err
	}
	if count > 0 {
		initializedCache.Store(true)
		return true, nil
	}
	return false, nil
}

func CompleteFresh(ctx context.Context, in FreshInput) (*models.User, error) {
	if !institution.IsValidMemberType(in.MemberType) {
		return nil, fmt.Errorf("setup: invalid member_type %q", in.MemberType)
	}

	var created *models.User
	err := db.Transaction(ctx, func(txCtx context.Context) error {
		if _, err := db.Exec(txCtx, `SELECT pg_advisory_xact_lock(?)`, setupAdvisoryLockID); err != nil {
			return err
		}

		count, err := model.Query[models.User]().Count(txCtx)
		if err != nil {
			return err
		}
		if count > 0 {
			return ErrAlreadyInitialized
		}

		if err := SeedRolesAndPermissions(txCtx); err != nil {
			return err
		}

		user, err := actions.CreateUser(txCtx, actions.NewUser{
			Username: in.Username,
			Name:     in.Name,
			Email:    in.Email,
			Password: in.Password,
			RoleName: "superadmin",
		})
		if err != nil {
			return err
		}
		created = user

		displayName := institution.DisplayName(in.MemberType, in.InstitutionName)
		settings := []struct {
			key, value, kind string
		}{
			{"install_mode", "fresh", "setup"},
			{"member_type", in.MemberType, "index"},
			{"instansi", displayName, "index"},
			{"kontak-alamat-footer", strings.TrimSpace(in.Address), "footer"},
			{"kontak-nomor-footer", strings.TrimSpace(in.Phone), "footer"},
			{"kontak-email-footer", strings.TrimSpace(in.InstitutionEmail), "footer"},
			{"website", strings.TrimSpace(in.Website), "footer"},
		}
		for _, s := range settings {
			if err := upsertSetting(txCtx, s.key, s.value, s.kind); err != nil {
				return err
			}
		}

		return EnsureBaseReferenceData(txCtx, in.MemberType, &user.ID)
	})
	if err != nil {
		return nil, err
	}

	initializedCache.Store(true)
	return created, nil
}

func (c MySQLConfig) DSN() string {
	return c.dsn(15 * time.Second)
}

func (c MySQLConfig) dsn(readTimeout time.Duration) string {
	port := c.Port
	if port <= 0 {
		port = 3306
	}
	cfg := mysql.NewConfig()
	cfg.User = strings.TrimSpace(c.Username)
	cfg.Passwd = c.Password
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(strings.TrimSpace(c.Host), strconv.Itoa(port))
	cfg.DBName = strings.TrimSpace(c.Database)
	cfg.ParseTime = true
	cfg.Timeout = 8 * time.Second
	if readTimeout > 0 {
		cfg.ReadTimeout = readTimeout
	}
	return cfg.FormatDSN()
}

func TestMySQL(ctx context.Context, cfg MySQLConfig) (MySQLSummary, error) {
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	mysqlDB, err := openLegacyMySQL(pingCtx, cfg, 15*time.Second)
	if err != nil {
		return MySQLSummary{}, err
	}
	defer mysqlDB.Close()

	var summary MySQLSummary
	if err := mysqlDB.QueryRowContext(pingCtx, `SELECT COUNT(*) FROM user`).Scan(&summary.UsersCount); err != nil {
		return MySQLSummary{}, fmt.Errorf("query legacy user count: %w", err)
	}
	if err := mysqlDB.QueryRowContext(pingCtx, `SELECT COUNT(*) FROM document`).Scan(&summary.DocumentsCount); err != nil {
		return MySQLSummary{}, fmt.Errorf("query legacy document count: %w", err)
	}

	var instansi sql.NullString
	if err := mysqlDB.QueryRowContext(pingCtx, `SELECT isi_konfig FROM frontend_config WHERE nama_konfig = 'instansi' LIMIT 1`).Scan(&instansi); err == nil && instansi.Valid {
		summary.DetectedInstitutionName = strings.TrimSpace(instansi.String)
	}

	return summary, nil
}

func openLegacyMySQL(ctx context.Context, cfg MySQLConfig, readTimeout time.Duration) (*sql.DB, error) {
	mysqlDB, err := sql.Open("mysql", cfg.dsn(readTimeout))
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}
	if err := mysqlDB.PingContext(ctx); err != nil {
		_ = mysqlDB.Close()
		return nil, fmt.Errorf("connect mysql: %w", err)
	}
	return mysqlDB, nil
}

func validateAdminAccount(name, username, email, password, confirmation string) error {
	if strings.TrimSpace(name) == "" {
		return invalidInput("name", "setup: admin name is required")
	}
	username = strings.TrimSpace(username)
	if username == "" {
		return invalidInput("username", "setup: admin username is required")
	}
	if len(username) > 100 || !adminUsernamePattern.MatchString(username) {
		return invalidInput("username", "setup: admin username must use letters, numbers, underscores, or dashes")
	}
	if strings.TrimSpace(email) == "" || !strings.Contains(email, "@") {
		return invalidInput("email", "setup: a valid admin email is required")
	}
	if len(password) < 8 {
		return invalidInput("password", "setup: admin password must be at least 8 characters")
	}
	if password != confirmation {
		return invalidInput("password_confirmation", "setup: admin password confirmation does not match")
	}
	return nil
}

func AdminRequired(createAdmin bool, legacyUsers int) bool {
	return createAdmin || legacyUsers == 0
}

func CompleteMigration(ctx context.Context, in MigrationInput) (*models.User, error) {
	if !institution.IsValidMemberType(in.MemberType) {
		return nil, invalidInput("member_type", fmt.Sprintf("setup: invalid member_type %q", in.MemberType))
	}

	pgDSN := config.From(ctx).Database.URL
	pgPool, err := pgxpool.New(ctx, pgDSN)
	if err != nil {
		return nil, fmt.Errorf("open postgres target: %w", err)
	}
	defer pgPool.Close()

	lockConn, err := pgPool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("acquire postgres advisory lock connection: %w", err)
	}
	if _, err := lockConn.Exec(ctx, `SELECT pg_advisory_lock($1)`, setupAdvisoryLockID); err != nil {
		lockConn.Release()
		return nil, fmt.Errorf("acquire setup advisory lock: %w", err)
	}
	defer func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = lockConn.Exec(unlockCtx, `SELECT pg_advisory_unlock($1)`, setupAdvisoryLockID)
		lockConn.Release()
	}()

	count, err := model.Query[models.User]().Count(ctx)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, ErrAlreadyInitialized
	}

	if in.CreateAdmin {
		if err := validateAdminAccount(in.AdminName, in.AdminUsername, in.AdminEmail, in.AdminPassword, in.AdminPasswordConfirmation); err != nil {
			return nil, err
		}
	}

	pingCtx, cancelPing := context.WithTimeout(ctx, 10*time.Second)
	mysqlDB, err := openLegacyMySQL(pingCtx, in.MySQL, 0)
	if err != nil {
		cancelPing()
		return nil, invalidInput("mysql_host", err.Error())
	}
	defer mysqlDB.Close()

	var legacyUsers int
	if err := mysqlDB.QueryRowContext(pingCtx, `SELECT COUNT(*) FROM user`).Scan(&legacyUsers); err != nil {
		cancelPing()
		return nil, invalidInput("mysql_host", fmt.Sprintf("count legacy users: %v", err))
	}

	needAdmin := AdminRequired(in.CreateAdmin, legacyUsers)
	if needAdmin {
		if err := validateAdminAccount(in.AdminName, in.AdminUsername, in.AdminEmail, in.AdminPassword, in.AdminPasswordConfirmation); err != nil {
			cancelPing()
			return nil, err
		}
		var taken int
		if err := mysqlDB.QueryRowContext(pingCtx, "SELECT COUNT(*) FROM `user` WHERE username = ?", strings.TrimSpace(in.AdminUsername)).Scan(&taken); err != nil {
			cancelPing()
			return nil, invalidInput("mysql_host", fmt.Sprintf("check legacy username: %v", err))
		}
		if taken > 0 {
			cancelPing()
			return nil, invalidInput("username", "That username already exists in the legacy database.")
		}
	}
	cancelPing()

	filesPath := strings.TrimSpace(in.LegacyFilesPath)
	if filesPath != "" {
		info, err := os.Stat(filesPath)
		if err != nil || !info.IsDir() {
			return nil, invalidInput("legacy_files_path", "Legacy files path does not exist.")
		}
	}

	if _, err := migration.RunDB(ctx, pgPool, mysqlDB, migration.DBOptions{
		BatchSize: 500,
	}); err != nil {
		return nil, fmt.Errorf("migrate legacy database: %w", err)
	}

	var fileErr error
	if filesPath != "" {
		if _, err := migration.RunFiles(ctx, migration.FileOptions{
			SourceRoot:  filesPath,
			Concurrency: 4,
			VerifyDB:    true,
		}); err != nil {
			fileErr = err
		}
	}

	var created *models.User
	err = db.Transaction(ctx, func(txCtx context.Context) error {
		if err := SeedRolesAndPermissions(txCtx); err != nil {
			return err
		}

		if err := upsertSetting(txCtx, "install_mode", "migration", "setup"); err != nil {
			return err
		}
		if err := upsertSetting(txCtx, "member_type", in.MemberType, "index"); err != nil {
			return err
		}
		if name := strings.TrimSpace(in.InstitutionName); name != "" {
			if err := upsertSetting(txCtx, "instansi", institution.DisplayName(in.MemberType, name), "index"); err != nil {
				return err
			}
		}

		if needAdmin {
			user, err := actions.CreateUser(txCtx, actions.NewUser{
				Username: in.AdminUsername,
				Name:     in.AdminName,
				Email:    in.AdminEmail,
				Password: in.AdminPassword,
				RoleName: "superadmin",
			})
			if err != nil {
				return err
			}
			created = user
		}

		var actorID *int64
		if created != nil {
			actorID = &created.ID
		}
		return EnsureBaseReferenceData(txCtx, in.MemberType, actorID)
	})
	if err != nil {
		return nil, err
	}

	initializedCache.Store(true)
	if fileErr != nil {
		return created, &FileSyncError{Err: fileErr}
	}
	return created, nil
}

func SeedRolesAndPermissions(ctx context.Context) error {
	if err := models.RenameLegacyRoles(ctx); err != nil {
		return err
	}

	registrar := permission.From(ctx)
	for name := range models.RolePermissions {
		if _, err := registrar.FindOrCreateRole(ctx, name, models.PermissionGuard); err != nil {
			return err
		}
	}
	for _, name := range models.AppPermissions {
		if _, err := registrar.FindOrCreatePermission(ctx, name, models.PermissionGuard); err != nil {
			return err
		}
	}
	for role, perms := range models.RolePermissions {
		refs := make([]permission.Ref, 0, len(perms))
		for _, perm := range perms {
			refs = append(refs, permission.Name(perm))
		}
		if err := registrar.SyncRolePermissions(ctx, permission.Name(role), models.PermissionGuard, refs...); err != nil {
			return err
		}
	}
	return nil
}

func EnsureBaseReferenceData(ctx context.Context, memberTypeKey string, actorID *int64) error {
	now := time.Now()

	// Ensure Indonesian language exists.
	if _, err := model.Query[models.Language]().WhereEq("name", "Indonesia").First(ctx); err != nil {
		if !db.IsNotFound(err) {
			return err
		}
		lang := models.Language{Name: "Indonesia", CreatedBy: actorID, UpdatedBy: actorID, CreatedAt: &now, UpdatedAt: &now}
		if err := model.Create(ctx, &lang); err != nil {
			return err
		}
	}

	// Ensure standard legal statuses exist.
	for _, statusName := range []string{"Berlaku", "Tidak Berlaku"} {
		if _, err := model.Query[models.LegalStatus]().WhereEq("name", statusName).First(ctx); err != nil {
			if !db.IsNotFound(err) {
				return err
			}
			st := models.LegalStatus{Name: statusName, CreatedAt: &now, UpdatedAt: &now}
			if err := model.Create(ctx, &st); err != nil {
				return err
			}
		}
	}

	// Ensure the 4 root document_types (IDs 1..4) exist.
	roots := []struct {
		id   int64
		code string
		name string
	}{
		{1, "1", "PERATURAN PERUNDANG-UNDANGAN"},
		{2, "2", "MONOGRAFI HUKUM"},
		{3, "3", "ARTIKEL/MAJALAH HUKUM"},
		{4, "4", "PUTUSAN"},
	}
	for _, root := range roots {
		if _, err := db.Exec(ctx, `
			INSERT INTO document_types (id, code, parent_id, name, abbreviation, is_integrated, created_by, updated_by, created_at, updated_at)
			VALUES (?, ?, NULL, ?, ?, true, ?, ?, ?, ?)
			ON CONFLICT (id) DO NOTHING
		`, root.id, root.code, root.name, root.name, actorID, actorID, now, now); err != nil {
			return err
		}
	}
	if _, err := db.Exec(ctx, `
		SELECT setval(pg_get_serial_sequence('document_types', 'id'), COALESCE((SELECT MAX(id) FROM document_types), 4), true)
	`); err != nil {
		return err
	}

	mt, ok := institution.FindMemberType(memberTypeKey)
	if !ok {
		return nil
	}

	rootID := int64(1)
	specs := make([]institution.RegulationTypeSpec, 0, len(mt.Regulations)+len(institution.NationalRegulations()))
	specs = append(specs, mt.Regulations...)
	specs = append(specs, institution.NationalRegulations()...)

	for _, spec := range specs {
		existing, err := model.Query[models.DocumentType]().
			WhereEq("parent_id", rootID).
			WhereEq("name", spec.Name).
			First(ctx)
		if err == nil && existing.ID > 0 {
			continue
		}
		if err != nil && !db.IsNotFound(err) {
			return err
		}

		dt := models.DocumentType{
			Code:         "1",
			ParentID:     &rootID,
			Name:         spec.Name,
			Abbreviation: spec.Abbreviation,
			IsIntegrated: true,
			CreatedBy:    actorID,
			UpdatedBy:    actorID,
			CreatedAt:    &now,
			UpdatedAt:    &now,
		}
		if err := model.Create(ctx, &dt); err != nil {
			return err
		}
		dt.Code = fmt.Sprintf("1:%d", dt.ID)
		if err := model.Save(ctx, &dt); err != nil {
			return err
		}
	}

	return nil
}

func upsertSetting(ctx context.Context, key, value, kind string) error {
	now := time.Now()
	existing, err := model.Query[models.SiteSetting]().WhereEq("key", key).First(ctx)
	if err == nil {
		existing.Value = &value
		existing.UpdatedAt = &now
		if existing.Kind == nil || *existing.Kind == "" {
			existing.Kind = &kind
		}
		return model.Save(ctx, &existing)
	}
	if !db.IsNotFound(err) {
		return err
	}

	item := models.SiteSetting{
		Key:       key,
		Value:     &value,
		Kind:      &kind,
		CreatedAt: &now,
		UpdatedAt: &now,
	}
	return model.Create(ctx, &item)
}

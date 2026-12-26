package setup

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/institution"
	appsetup "app/services/setup"
)

type SetupForm struct {
	InstallMode          string `json:"install_mode"`
	Name                 string `json:"name"`
	Username             string `json:"username"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
	MemberType           string `json:"member_type"`
	InstitutionName      string `json:"institution_name"`
	Address              string `json:"address"`
	Phone                string `json:"phone"`
	InstitutionEmail     string `json:"institution_email"`
	Website              string `json:"website"`
	MySQLHost            string `json:"mysql_host"`
	MySQLPort            int    `json:"mysql_port"`
	MySQLDatabase        string `json:"mysql_database"`
	MySQLUsername        string `json:"mysql_username"`
	MySQLPassword        string `json:"mysql_password"`
	LegacyFilesPath      string `json:"legacy_files_path"`
	CreateAdmin          bool   `json:"create_admin"`
}

func (f *SetupForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.InstallMode, rule.Required, rule.In("fresh", "migration")),
		rule.Field(&f.MemberType, rule.Required, rule.Func(validMemberType)),
		rule.Field(&f.InstitutionName, rule.Required, rule.Max(255)),
		rule.Field(&f.Website, rule.Max(500), rule.Func(optionalHTTPURL)),
		rule.Field(&f.InstitutionEmail, rule.Email, rule.Max(255)),
	)
}

type TestMySQLForm struct {
	MySQLHost     string `json:"mysql_host"`
	MySQLPort     int    `json:"mysql_port"`
	MySQLDatabase string `json:"mysql_database"`
	MySQLUsername string `json:"mysql_username"`
	MySQLPassword string `json:"mysql_password"`
}

func (f *TestMySQLForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MySQLHost, rule.Required, rule.Max(255)),
		rule.Field(&f.MySQLPort, rule.Min(1), rule.Max(65535)),
		rule.Field(&f.MySQLDatabase, rule.Required, rule.Max(255)),
		rule.Field(&f.MySQLUsername, rule.Required, rule.Max(255)),
	)
}

func Create(r *web.Request) *web.Response {
	if resp := redirectIfInitialized(r); resp != nil {
		return resp
	}

	return inertia.Render("setup/Wizard", inertia.Props{
		"member_types": institution.MemberTypeOptions(),
	})
}

func TestMySQL(r *web.Request) *web.Response {
	initialized, err := appsetup.IsInitialized(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	if initialized {
		return web.Abort(http.StatusForbidden)
	}

	in, err := r.Validate[TestMySQLForm]()
	if err != nil {
		return web.Fail(err)
	}

	summary, err := appsetup.TestMySQL(r.Context(), appsetup.MySQLConfig{
		Host:     in.MySQLHost,
		Port:     in.MySQLPort,
		Database: in.MySQLDatabase,
		Username: in.MySQLUsername,
		Password: in.MySQLPassword,
	})
	if err != nil {
		return web.JSON(map[string]any{
			"ok":    false,
			"error": "Could not connect to MySQL or read the legacy ILDIS tables.",
		}).WithStatus(http.StatusUnprocessableEntity)
	}

	return web.JSON(map[string]any{
		"ok":      true,
		"summary": summary,
	})
}

func Store(r *web.Request) *web.Response {
	if resp := redirectIfInitialized(r); resp != nil {
		return resp
	}

	in, err := r.Validate[SetupForm]()
	if err != nil {
		return web.Fail(err)
	}

	if in.InstallMode == "fresh" {
		if invalid := validateFreshAdminAndContact(in); invalid != nil {
			return invalid
		}
		user, err := appsetup.CompleteFresh(r.Context(), appsetup.FreshInput{
			Name:             in.Name,
			Username:         in.Username,
			Email:            in.Email,
			Password:         in.Password,
			MemberType:       in.MemberType,
			InstitutionName:  in.InstitutionName,
			Address:          in.Address,
			Phone:            in.Phone,
			InstitutionEmail: in.InstitutionEmail,
			Website:          in.Website,
		})
		if err != nil {
			if errors.Is(err, appsetup.ErrAlreadyInitialized) {
				return redirectIfInitialized(r)
			}
			return web.Fail(err)
		}
		if err := laravelauth.Login(r, user, false); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "toast", "Setup completed. Welcome to your JDIH portal.")
		return web.Redirect("/admin")
	}

	if invalid := validateMigrationInputs(in); invalid != nil {
		return invalid
	}

	user, err := appsetup.CompleteMigration(r.Context(), appsetup.MigrationInput{
		MySQL: appsetup.MySQLConfig{
			Host:     in.MySQLHost,
			Port:     in.MySQLPort,
			Database: in.MySQLDatabase,
			Username: in.MySQLUsername,
			Password: in.MySQLPassword,
		},
		LegacyFilesPath:           in.LegacyFilesPath,
		MemberType:                in.MemberType,
		InstitutionName:           in.InstitutionName,
		CreateAdmin:               in.CreateAdmin,
		AdminName:                 in.Name,
		AdminUsername:             in.Username,
		AdminEmail:                in.Email,
		AdminPassword:             in.Password,
		AdminPasswordConfirmation: in.PasswordConfirmation,
	})
	fileSyncFailed := false
	fileSyncMessage := ""
	if err != nil {
		if errors.Is(err, appsetup.ErrAlreadyInitialized) {
			return redirectIfInitialized(r)
		}
		var fileErr *appsetup.FileSyncError
		if errors.As(err, &fileErr) {
			fileSyncFailed = true
			fileSyncMessage = fileErr.Error()
			inertia.Flash(r, "toast", fileSyncMessage)
		} else {
			return migrationInvalid(err)
		}
	}

	if user != nil {
		if err := laravelauth.Login(r, user, false); err != nil {
			return web.Fail(err)
		}
		if !fileSyncFailed {
			inertia.Flash(r, "toast", "Migration completed. Welcome to your JDIH portal.")
		}
		return web.Redirect("/admin")
	}

	if fileSyncFailed {
		return web.Redirect("/login").With("status", fileSyncMessage)
	}
	inertia.Flash(r, "toast", "Migration completed. Please sign in with your migrated account.")
	return web.Redirect("/login")
}

func migrationInvalid(err error) *web.Response {
	var input *appsetup.InputError
	if errors.As(err, &input) {
		return web.Invalid(input.Field, input.Message)
	}
	return web.Invalid("mysql_host", err.Error())
}

func redirectIfInitialized(r *web.Request) *web.Response {
	initialized, err := appsetup.IsInitialized(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	if !initialized {
		return nil
	}
	if models.CurrentUser(r) != nil {
		return web.Redirect("/admin")
	}
	return web.Redirect("/login")
}

func validateFreshAdminAndContact(in SetupForm) *web.Response {
	if invalid := validateAdminFields(in); invalid != nil {
		return invalid
	}
	if strings.TrimSpace(in.Address) == "" {
		return web.Invalid("address", "Address is required.")
	}
	if len(strings.TrimSpace(in.Phone)) > 100 {
		return web.Invalid("phone", "Phone must be at most 100 characters.")
	}
	return nil
}

func validateMigrationInputs(in SetupForm) *web.Response {
	if strings.TrimSpace(in.MySQLHost) == "" {
		return web.Invalid("mysql_host", "MySQL host is required.")
	}
	if strings.TrimSpace(in.MySQLDatabase) == "" {
		return web.Invalid("mysql_database", "MySQL database is required.")
	}
	if strings.TrimSpace(in.MySQLUsername) == "" {
		return web.Invalid("mysql_username", "MySQL username is required.")
	}
	if in.CreateAdmin {
		return validateAdminFields(in)
	}
	return nil
}

func validateAdminFields(in SetupForm) *web.Response {
	if strings.TrimSpace(in.Name) == "" {
		return web.Invalid("name", "Full name is required.")
	}
	username := strings.TrimSpace(in.Username)
	if username == "" {
		return web.Invalid("username", "Username is required.")
	}
	if len(username) > 100 || !validAdminUsername(username) {
		return web.Invalid("username", "Username may only contain letters, numbers, underscores, or dashes.")
	}
	if strings.TrimSpace(in.Email) == "" || !strings.Contains(in.Email, "@") {
		return web.Invalid("email", "A valid email address is required.")
	}
	if len(in.Password) < 8 {
		return web.Invalid("password", "Password must be at least 8 characters.")
	}
	if in.Password != in.PasswordConfirmation {
		return web.Invalid("password_confirmation", "Password confirmation does not match.")
	}
	return nil
}

func validAdminUsername(username string) bool {
	for _, r := range username {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			continue
		}
		return false
	}
	return username != ""
}

func validMemberType(_ context.Context, field validation.Field) error {
	if !institution.IsValidMemberType(field.String()) {
		return field.Fail("Select a valid JDIH member type.")
	}
	return nil
}

func optionalHTTPURL(_ context.Context, field validation.Field) error {
	value := strings.TrimSpace(field.String())
	if value == "" || value == "#" {
		return nil
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return field.Fail("Enter a valid http or https URL.")
	}
	return nil
}

package site

import (
	"context"
	"net/url"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/institution"
	"app/services/storage"
)

type Props struct {
	Instansi   string `json:"instansi"`
	MemberType string `json:"member_type"`
	Alamat     string `json:"alamat"`
	Telepon    string `json:"telepon"`
	Email      string `json:"email"`
	Website    string `json:"website"`
	Logo       string `json:"logo"`
}

func LoadProps(ctx context.Context) (Props, error) {
	values, err := loadValues(ctx,
		"instansi",
		"member_type",
		"kontak-alamat-footer",
		"kontak-nomor-footer",
		"kontak-email-footer",
		"website",
		"logo-header",
	)
	if err != nil {
		return Props{}, err
	}

	return Props{
		Instansi:   values["instansi"],
		MemberType: values["member_type"],
		Alamat:     values["kontak-alamat-footer"],
		Telepon:    values["kontak-nomor-footer"],
		Email:      values["kontak-email-footer"],
		Website:    values["website"],
		Logo:       storage.DocumentURL(values["logo-header"]),
	}, nil
}

func LoadRegulationNaming(ctx context.Context) (institution.RegulationNaming, error) {
	values, err := loadValues(ctx, "member_type", "instansi")
	if err != nil {
		return institution.RegulationNaming{}, err
	}
	return institution.BuildRegulationNaming(values["member_type"], values["instansi"]), nil
}

func EnsureInstitutionInitiator(ctx context.Context, actorID *int64) error {
	values, err := loadValues(ctx, "instansi")
	if err != nil {
		return err
	}
	name := strings.TrimSpace(values["instansi"])
	if name == "" {
		return nil
	}

	count, err := model.Query[models.Initiator]().
		WhereRaw("LOWER(TRIM(name)) = ?", strings.ToLower(name)).
		Count(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	now := date.Now(ctx)
	status := "Publish"
	item := models.Initiator{
		Name:      name,
		Status:    &status,
		CreatedBy: actorID,
		UpdatedBy: actorID,
		CreatedAt: &now,
		UpdatedAt: &now,
	}
	return model.Create(ctx, &item)
}

func UpsertSetting(ctx context.Context, key, value, kind string) error {
	now := date.Now(ctx)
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

func IsValidOptionalHTTPURL(raw string) bool {
	value := strings.TrimSpace(raw)
	if value == "" || value == "#" {
		return true
	}
	parsed, err := url.Parse(value)
	return err == nil && parsed.Host != "" && (parsed.Scheme == "http" || parsed.Scheme == "https")
}

func loadValues(ctx context.Context, keys ...string) (map[string]string, error) {
	settings, err := model.Query[models.SiteSetting]().
		WhereIn("key", keys).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	values := make(map[string]string, len(settings))
	for _, setting := range settings {
		if setting.Value != nil {
			values[setting.Key] = *setting.Value
		}
	}
	return values, nil
}

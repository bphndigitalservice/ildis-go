package site

import (
	"context"

	"go.laravel.com/model"

	"app/models"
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
	settings, err := model.Query[models.SiteSetting]().
		WhereIn("key", []string{
			"instansi",
			"member_type",
			"kontak-alamat-footer",
			"kontak-nomor-footer",
			"kontak-email-footer",
			"website",
			"logo-header",
		}).
		Get(ctx)
	if err != nil {
		return Props{}, err
	}

	values := make(map[string]string, len(settings))
	for _, setting := range settings {
		if setting.Value != nil {
			values[setting.Key] = *setting.Value
		}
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

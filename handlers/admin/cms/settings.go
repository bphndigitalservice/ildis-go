package cms

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/institution"
	"app/services/site"
	appstorage "app/services/storage"
)

type settingKind string

const (
	kindText     settingKind = "text"
	kindTextarea settingKind = "textarea"
	kindURL      settingKind = "url"
	kindEmail    settingKind = "email"
	kindSelect   settingKind = "select"
	kindImage    settingKind = "image"
	kindDocument settingKind = "document"
)

type selectOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type settingField struct {
	Key      string
	Label    string
	Hint     string
	Kind     settingKind
	Group    string
	SiteKind string
	Accept   string
	Options  []selectOption
}

type settingGroup struct {
	ID          string
	Title       string
	Description string
}

type settingFieldProps struct {
	Key      string         `json:"key"`
	Label    string         `json:"label"`
	Hint     string         `json:"hint,omitempty"`
	Kind     string         `json:"kind"`
	Value    string         `json:"value"`
	FileURL  string         `json:"file_url,omitempty"`
	FileName string         `json:"file_name,omitempty"`
	Accept   string         `json:"accept,omitempty"`
	Options  []selectOption `json:"options,omitempty"`
}

type settingGroupProps struct {
	ID          string              `json:"id"`
	Title       string              `json:"title"`
	Description string              `json:"description"`
	Fields      []settingFieldProps `json:"fields"`
}

const (
	imageAccept    = "image/png,image/jpeg,image/webp,.png,.jpg,.jpeg,.webp"
	documentAccept = "image/png,image/jpeg,image/webp,application/pdf,.png,.jpg,.jpeg,.webp,.pdf"
)

var settingGroups = []settingGroup{
	{ID: "identitas", Title: "Identitas", Description: "Nama instansi, logo, dan deskripsi yang tampil di situs."},
	{ID: "kontak", Title: "Kontak", Description: "Alamat, telepon, dan surel di bagian bawah situs."},
	{ID: "profil", Title: "Halaman profil", Description: "Teks dan berkas yang tampil di halaman Tentang Kami."},
	{ID: "kanal", Title: "Media sosial dan kanal", Description: "Tautan resmi yang tampil di halaman profil."},
}

var settingFields = []settingField{
	{Key: "instansi", Label: "Nama instansi", Hint: "Tampil di kepala dan kaki situs.", Kind: kindText, Group: "identitas", SiteKind: "index"},
	{Key: "member_type", Label: "Jenis anggota JDIHN", Hint: "Menentukan jenis peraturan utama dan awalan judul otomatis.", Kind: kindSelect, Group: "identitas", SiteKind: "index", Options: memberTypeSelectOptions()},
	{Key: "logo-header", Label: "Logo", Hint: "PNG, JPG, atau WebP. Berkas diperiksa dari isinya, bukan dari nama.", Kind: kindImage, Group: "identitas", SiteKind: "index", Accept: imageAccept},
	{Key: "deskripsi-footer", Label: "Deskripsi situs", Hint: "Ringkasan singkat tentang JDIH.", Kind: kindTextarea, Group: "identitas", SiteKind: "footer"},
	{Key: "kontak-alamat-footer", Label: "Alamat", Kind: kindTextarea, Group: "kontak", SiteKind: "footer"},
	{Key: "kontak-nomor-footer", Label: "Telepon", Kind: kindText, Group: "kontak", SiteKind: "footer"},
	{Key: "kontak-email-footer", Label: "Surel", Kind: kindEmail, Group: "kontak", SiteKind: "footer"},
	{Key: "website", Label: "Situs web", Hint: "Alamat situs resmi instansi.", Kind: kindURL, Group: "kontak", SiteKind: "footer"},
	{Key: "sekilas-sejarah", Label: "Sejarah", Kind: kindTextarea, Group: "profil", SiteKind: "tentang-kami"},
	{Key: "visi", Label: "Visi", Kind: kindTextarea, Group: "profil", SiteKind: "tentang-kami"},
	{Key: "misi", Label: "Misi", Kind: kindTextarea, Group: "profil", SiteKind: "tentang-kami"},
	{Key: "dasar-hukum", Label: "Dasar hukum", Kind: kindTextarea, Group: "profil", SiteKind: "tentang-kami"},
	{Key: "timpengelola", Label: "Tim pengelola", Kind: kindTextarea, Group: "profil", SiteKind: "tentang-kami"},
	{Key: "strukturjdih", Label: "Struktur organisasi JDIH", Hint: "Gambar struktur. PNG, JPG, atau WebP.", Kind: kindImage, Group: "profil", SiteKind: "tentang-kami", Accept: imageAccept},
	{Key: "strukturbaghukum", Label: "Struktur bagian hukum", Hint: "Gambar struktur. PNG, JPG, atau WebP.", Kind: kindImage, Group: "profil", SiteKind: "tentang-kami", Accept: imageAccept},
	{Key: "sop", Label: "Standar operasional prosedur", Hint: "Gambar atau PDF. Jenis berkas diperiksa dari isinya.", Kind: kindDocument, Group: "profil", SiteKind: "tentang-kami", Accept: documentAccept},
	{Key: "facebook", Label: "Facebook", Kind: kindURL, Group: "kanal", SiteKind: "icon"},
	{Key: "instagram", Label: "Instagram", Kind: kindURL, Group: "kanal", SiteKind: "icon"},
	{Key: "youtube", Label: "YouTube", Kind: kindURL, Group: "kanal", SiteKind: "icon"},
	{Key: "video", Label: "Video profil", Kind: kindURL, Group: "kanal", SiteKind: "icon"},
	{Key: "ikm", Label: "Indeks kepuasan masyarakat", Kind: kindURL, Group: "kanal", SiteKind: "icon"},
	{Key: "android", Label: "Aplikasi Android", Kind: kindURL, Group: "kanal", SiteKind: "icon"},
	{Key: "ios", Label: "Aplikasi iOS", Hint: "Kosongkan atau isi # jika tautan belum tersedia.", Kind: kindURL, Group: "kanal", SiteKind: "icon"},
}

type SettingsForm struct {
	Instansi           string      `json:"instansi"`
	MemberType         string      `json:"member_type"`
	LogoHeader         *web.Upload `json:"logo-header"`
	DeskripsiFooter    string      `json:"deskripsi-footer"`
	KontakAlamatFooter string      `json:"kontak-alamat-footer"`
	KontakNomorFooter  string      `json:"kontak-nomor-footer"`
	KontakEmailFooter  string      `json:"kontak-email-footer"`
	Website            string      `json:"website"`
	SekilasSejarah     string      `json:"sekilas-sejarah"`
	Visi               string      `json:"visi"`
	Misi               string      `json:"misi"`
	DasarHukum         string      `json:"dasar-hukum"`
	Timpengelola       string      `json:"timpengelola"`
	StrukturJDIH       *web.Upload `json:"strukturjdih"`
	StrukturBagHukum   *web.Upload `json:"strukturbaghukum"`
	SOP                *web.Upload `json:"sop"`
	Facebook           string      `json:"facebook"`
	Instagram          string      `json:"instagram"`
	YouTube            string      `json:"youtube"`
	Video              string      `json:"video"`
	IKM                string      `json:"ikm"`
	Android            string      `json:"android"`
	IOS                string      `json:"ios"`
}

func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Instansi, rule.Max(255)),
		rule.Field(&f.MemberType, rule.Max(100), rule.Func(optionalMemberType)),
		rule.Field(&f.LogoHeader, rule.Image, rule.Max(10240)),
		rule.Field(&f.DeskripsiFooter, rule.Max(20000)),
		rule.Field(&f.KontakAlamatFooter, rule.Max(20000)),
		rule.Field(&f.KontakNomorFooter, rule.Max(100)),
		rule.Field(&f.KontakEmailFooter, rule.Email, rule.Max(255)),
		rule.Field(&f.Website, rule.Max(500), rule.Func(optionalHTTPURL)),
		rule.Field(&f.SekilasSejarah, rule.Max(20000)),
		rule.Field(&f.Visi, rule.Max(20000)),
		rule.Field(&f.Misi, rule.Max(20000)),
		rule.Field(&f.DasarHukum, rule.Max(20000)),
		rule.Field(&f.Timpengelola, rule.Max(20000)),
		rule.Field(&f.StrukturJDIH, rule.Image, rule.Max(10240)),
		rule.Field(&f.StrukturBagHukum, rule.Image, rule.Max(10240)),
		rule.Field(&f.SOP, rule.Max(10240), rule.Func(sopFile)),
		rule.Field(&f.Facebook, rule.Max(500), rule.Func(optionalHTTPURL)),
		rule.Field(&f.Instagram, rule.Max(500), rule.Func(optionalHTTPURL)),
		rule.Field(&f.YouTube, rule.Max(500), rule.Func(optionalHTTPURL)),
		rule.Field(&f.Video, rule.Max(500), rule.Func(optionalHTTPURL)),
		rule.Field(&f.IKM, rule.Max(500), rule.Func(optionalHTTPURL)),
		rule.Field(&f.Android, rule.Max(500), rule.Func(optionalHTTPURL)),
		rule.Field(&f.IOS, rule.Max(500), rule.Func(optionalHTTPURL)),
	)
}

func (f *SettingsForm) textValues() map[string]string {
	return map[string]string{
		"instansi":             strings.TrimSpace(f.Instansi),
		"member_type":          strings.TrimSpace(f.MemberType),
		"deskripsi-footer":     strings.TrimSpace(f.DeskripsiFooter),
		"kontak-alamat-footer": strings.TrimSpace(f.KontakAlamatFooter),
		"kontak-nomor-footer":  strings.TrimSpace(f.KontakNomorFooter),
		"kontak-email-footer":  strings.TrimSpace(f.KontakEmailFooter),
		"website":              strings.TrimSpace(f.Website),
		"sekilas-sejarah":      strings.TrimSpace(f.SekilasSejarah),
		"visi":                 strings.TrimSpace(f.Visi),
		"misi":                 strings.TrimSpace(f.Misi),
		"dasar-hukum":          strings.TrimSpace(f.DasarHukum),
		"timpengelola":         strings.TrimSpace(f.Timpengelola),
		"facebook":             strings.TrimSpace(f.Facebook),
		"instagram":            strings.TrimSpace(f.Instagram),
		"youtube":              strings.TrimSpace(f.YouTube),
		"video":                strings.TrimSpace(f.Video),
		"ikm":                  strings.TrimSpace(f.IKM),
		"android":              strings.TrimSpace(f.Android),
		"ios":                  strings.TrimSpace(f.IOS),
	}
}

func (f *SettingsForm) uploads() map[string]*web.Upload {
	return map[string]*web.Upload{
		"logo-header":      f.LogoHeader,
		"strukturjdih":     f.StrukturJDIH,
		"strukturbaghukum": f.StrukturBagHukum,
		"sop":              f.SOP,
	}
}

func SettingsIndex(r *web.Request) *web.Response {
	return web.Redirect("/admin/cms/settings/" + settingGroups[0].ID)
}

func SettingsShow(r *web.Request) *web.Response {
	section, ok := settingGroupByID(r.PathValue("section"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	settings, err := model.Query[models.SiteSetting]().Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}

	values := make(map[string]string, len(settings))
	for _, setting := range settings {
		if setting.Value != nil {
			values[setting.Key] = *setting.Value
		}
	}

	return inertia.Render("admin/cms/Settings", inertia.Props{
		"groups":  groupedSettings(values),
		"section": section.ID,
	})
}

func UpdateSetting(r *web.Request) *web.Response {
	section, ok := settingGroupByID(r.PathValue("section"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	in, err := r.Validate[SettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if section.ID == "identitas" && strings.TrimSpace(in.Instansi) == "" {
		return web.Invalid("instansi", "Nama instansi wajib diisi.")
	}

	ctx := r.Context()
	for _, field := range settingFields {
		if field.Group != section.ID || field.Kind == kindImage || field.Kind == kindDocument {
			continue
		}
		if err := site.UpsertSetting(ctx, field.Key, in.textValues()[field.Key], field.SiteKind); err != nil {
			return web.Fail(err)
		}
	}
	if section.ID == "identitas" {
		if err := site.EnsureInstitutionInitiator(ctx, models.CurrentUserID(r)); err != nil {
			return web.Fail(err)
		}
	}

	for key, upload := range in.uploads() {
		if upload == nil {
			continue
		}
		field, ok := settingFieldByKey(key)
		if !ok || field.Group != section.ID {
			continue
		}
		name, err := storeSettingFile(r, key, upload)
		if err != nil {
			return web.Fail(err)
		}
		if err := site.UpsertSetting(ctx, field.Key, name, field.SiteKind); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Pengaturan disimpan.")
	return web.Redirect("/admin/cms/settings/" + section.ID)
}

func groupedSettings(values map[string]string) []settingGroupProps {
	fieldsByGroup := make(map[string][]settingFieldProps, len(settingGroups))
	for _, field := range settingFields {
		value := values[field.Key]
		item := settingFieldProps{
			Key:     field.Key,
			Label:   field.Label,
			Hint:    field.Hint,
			Kind:    string(field.Kind),
			Value:   value,
			Accept:  field.Accept,
			Options: field.Options,
		}
		if field.Kind == kindImage || field.Kind == kindDocument {
			item.FileName = appstorage.DocumentBaseName(value)
			item.FileURL = appstorage.DocumentURL(value)
		}
		fieldsByGroup[field.Group] = append(fieldsByGroup[field.Group], item)
	}

	groups := make([]settingGroupProps, 0, len(settingGroups))
	for _, group := range settingGroups {
		groups = append(groups, settingGroupProps{
			ID:          group.ID,
			Title:       group.Title,
			Description: group.Description,
			Fields:      fieldsByGroup[group.ID],
		})
	}
	return groups
}

func memberTypeSelectOptions() []selectOption {
	types := institution.AllMemberTypes()
	options := make([]selectOption, 0, len(types))
	for _, mt := range types {
		options = append(options, selectOption{Value: mt.Key, Label: mt.Label})
	}
	return options
}

func storeSettingFile(r *web.Request, key string, upload *web.Upload) (string, error) {
	ext := upload.Extension()
	if ext == "jpeg" {
		ext = "jpg"
	}
	name := key + "." + ext
	if _, err := upload.StoreAs(r, storage.From(r), "dokumen", name); err != nil {
		return "", err
	}
	return name, nil
}

func settingFieldByKey(key string) (settingField, bool) {
	for _, field := range settingFields {
		if field.Key == key {
			return field, true
		}
	}
	return settingField{}, false
}

func settingGroupByID(id string) (settingGroup, bool) {
	for _, group := range settingGroups {
		if group.ID == id {
			return group, true
		}
	}
	return settingGroup{}, false
}

func optionalMemberType(_ context.Context, field validation.Field) error {
	value := strings.TrimSpace(field.String())
	if value == "" {
		return nil
	}
	if !institution.IsValidMemberType(value) {
		return field.Fail("Pilih jenis anggota JDIHN yang valid.")
	}
	return nil
}

func optionalHTTPURL(_ context.Context, field validation.Field) error {
	if !site.IsValidOptionalHTTPURL(field.String()) {
		return field.Fail("Isi tautan http atau https.")
	}
	return nil
}

func sopFile(_ context.Context, field validation.Field) error {
	file, ok := field.File()
	if !ok {
		return nil
	}
	switch file.ContentType() {
	case "application/pdf", "image/jpeg", "image/png", "image/gif", "image/bmp", "image/webp":
		return nil
	default:
		return field.Fail("Unggah gambar atau PDF.")
	}
}

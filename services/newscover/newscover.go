package newscover

import (
	"context"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/buckket/go-blurhash"
	"github.com/spatie/laravel-medialibrary-go"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"
	_ "golang.org/x/image/webp"

	"app/models"
	appstorage "app/services/storage"
)

const (
	Collection  = "cover"
	Thumb       = "thumb"
	MaxFileSize = 10 << 20
)

var AllowedMIMETypes = []string{"image/jpeg", "image/png", "image/webp"}

type Payload struct {
	HasCover bool    `json:"has_cover"`
	URL      string  `json:"url,omitempty"`
	ThumbURL string  `json:"thumb_url,omitempty"`
	Blurhash *string `json:"blurhash,omitempty"`
}

func Attach(ctx context.Context, item *models.News, upload *web.Upload) error {
	file, err := upload.Open()
	if err != nil {
		return fmt.Errorf("open news cover upload: %w", err)
	}
	defer file.Close()

	media, err := medialibrary.AddMediaFromStream(ctx, item, upload.Name, file).
		ToMediaCollection(ctx, Collection)
	if err != nil {
		return err
	}

	if item.ImagePath != nil {
		item.ImagePath = nil
		if err := model.Save(ctx, item); err != nil {
			slog.WarnContext(ctx, "newscover: failed to clear legacy image_path", "news_id", item.ID, "error", err)
		}
	}

	rememberBlurhash(ctx, media)
	return nil
}

func RememberBlurhash(ctx context.Context, item *models.News) error {
	media, ok, err := firstCover(ctx, *item)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}

	rememberBlurhash(ctx, media)
	return nil
}

func rememberBlurhash(ctx context.Context, media medialibrary.Media) {
	hash, err := blurhashFromOriginal(ctx, media)
	if err != nil {
		slog.WarnContext(ctx, "newscover: blurhash encode failed", "media_id", media.ID, "error", err)
		return
	}
	if hash == "" {
		return
	}

	media.SetCustomProperty("blurhash", hash)
	if err := medialibrary.From(ctx).Save(ctx, &media); err != nil {
		slog.WarnContext(ctx, "newscover: blurhash save failed", "media_id", media.ID, "error", err)
	}
}

func Clear(ctx context.Context, item *models.News) error {
	owner, err := medialibrary.OwnerOf(item)
	if err != nil {
		return err
	}

	return medialibrary.From(ctx).ClearMediaCollection(ctx, owner, Collection)
}

func ForPublic(ctx context.Context, item models.News) (Payload, error) {
	return payload(ctx, item, "/berita/"+publicKey(item)+"/cover")
}

func ForAdmin(ctx context.Context, item models.News) (Payload, error) {
	return payload(ctx, item, "/admin/cms/news/"+strconv.FormatInt(item.ID, 10)+"/cover")
}

func ForPublicList(ctx context.Context, items []models.News) ([]Payload, error) {
	return payloadList(ctx, items, func(item models.News) string {
		return "/berita/" + publicKey(item) + "/cover"
	})
}

func ForAdminList(ctx context.Context, items []models.News) ([]Payload, error) {
	return payloadList(ctx, items, func(item models.News) string {
		return "/admin/cms/news/" + strconv.FormatInt(item.ID, 10) + "/cover"
	})
}

func Serve(r *web.Request, item models.News, conversion string) *web.Response {
	media, ok, err := firstCover(r, item)
	if err != nil {
		return web.Fail(err)
	}
	if ok {
		lib := medialibrary.From(r)
		disk, key, err := lib.Path(media, conversion)
		if conversion != "" && (err != nil || missingFile(r, disk, key)) {
			disk, key, err = lib.Path(media, "")
		}
		if err != nil {
			return web.Abort(http.StatusNotFound)
		}

		return web.DiskFile(storage.Use(disk), key)
	}

	if item.ImagePath == nil || *item.ImagePath == "" {
		return web.Abort(http.StatusNotFound)
	}
	key, err := appstorage.SafeKey(appstorage.NewsCoverDir, *item.ImagePath)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(storage.From(r), key)
}

func payload(ctx context.Context, item models.News, url string) (Payload, error) {
	media, hasMedia, err := firstCover(ctx, item)
	if err != nil {
		return Payload{}, err
	}

	return buildPayload(item, media, hasMedia, url), nil
}

func payloadList(ctx context.Context, items []models.News, baseURL func(models.News) string) ([]Payload, error) {
	out := make([]Payload, len(items))
	if len(items) == 0 {
		return out, nil
	}

	ownerIDs := make([]string, 0, len(items))
	for _, item := range items {
		ownerIDs = append(ownerIDs, strconv.FormatInt(item.ID, 10))
	}

	mediaByOwner, err := firstCoversByOwnerID(ctx, ownerIDs)
	if err != nil {
		return nil, err
	}

	for i, item := range items {
		media, hasMedia := mediaByOwner[strconv.FormatInt(item.ID, 10)]
		out[i] = buildPayload(item, media, hasMedia, baseURL(item))
	}

	return out, nil
}

func buildPayload(item models.News, media medialibrary.Media, hasMedia bool, url string) Payload {
	hasLegacy := item.ImagePath != nil && *item.ImagePath != ""
	if !hasMedia && !hasLegacy {
		return Payload{}
	}

	version := ""
	if hasMedia && media.ID > 0 {
		version = "?v=" + strconv.FormatInt(media.ID, 10)
	}

	thumbURL := url
	if hasMedia {
		thumbURL = url + "/thumb" + version
	}
	out := Payload{
		HasCover: true,
		URL:      url + version,
		ThumbURL: thumbURL,
	}
	if hasMedia {
		if hash, ok := media.CustomProperty("blurhash"); ok {
			if value, ok := hash.(string); ok && value != "" {
				out.Blurhash = &value
			}
		}
	}

	return out
}

func firstCoversByOwnerID(ctx context.Context, ownerIDs []string) (map[string]medialibrary.Media, error) {
	rows, err := model.Query[medialibrary.Media]().
		WhereEq("owner_type", models.News{}.MorphName()).
		WhereEq("collection_name", Collection).
		WhereIn("owner_id", ownerIDs).
		OrderBy("order_column").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	byOwner := make(map[string]medialibrary.Media, len(rows))
	for _, row := range rows {
		if _, exists := byOwner[row.OwnerID]; !exists {
			byOwner[row.OwnerID] = row
		}
	}

	return byOwner, nil
}

func firstCover(ctx context.Context, item models.News) (medialibrary.Media, bool, error) {
	owner, err := medialibrary.OwnerOf(&item)
	if err != nil {
		return medialibrary.Media{}, false, err
	}
	items, err := medialibrary.From(ctx).GetMedia(ctx, owner, Collection)
	if err != nil {
		return medialibrary.Media{}, false, err
	}
	if len(items) == 0 {
		return medialibrary.Media{}, false, nil
	}

	return items[0], true, nil
}

func missingFile(ctx context.Context, disk, key string) bool {
	exists, err := storage.Use(disk).Exists(ctx, key)
	return err != nil || !exists
}

func publicKey(item models.News) string {
	if item.Slug != nil && *item.Slug != "" {
		return *item.Slug
	}

	return strconv.FormatInt(item.ID, 10)
}

func blurhashFromOriginal(ctx context.Context, media medialibrary.Media) (string, error) {
	disk, key, err := medialibrary.From(ctx).Path(media, "")
	if err != nil {
		return "", err
	}
	file, err := storage.Use(disk).ReadStream(ctx, key)
	if err != nil {
		return "", err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return "", err
	}

	return blurhash.Encode(4, 3, img)
}

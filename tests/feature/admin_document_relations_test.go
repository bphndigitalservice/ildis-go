package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminDocumentRelationsSearchOnlyPublished(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user := client.Create(factories.User)
	tests.AssignRole(t, client, &user, "editor", "documents.manage")

	src := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Peraturan Sumber",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &src); err != nil {
		t.Fatal(err)
	}

	pubMatch := models.Document{
		DocumentTypeCode: models.DocumentTypeMonograph,
		Title:            "Naskah Akademik RUU_Khusus 100%",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &pubMatch); err != nil {
		t.Fatal(err)
	}

	draftMatch := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Draft RUU_Khusus 100%",
		IsPublished:      false,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &draftMatch); err != nil {
		t.Fatal(err)
	}

	res := client.ActingAs(&user).
		Get(fmt.Sprintf("/admin/documents/%d/relation-targets?q=%s", src.ID, url.QueryEscape("RUU_Khusus 100%"))).
		AssertOK()

	var payload struct {
		Items []struct {
			ID          int64  `json:"id"`
			Title       string `json:"title"`
			IsPublished bool   `json:"is_published"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(res.Body), &payload); err != nil {
		t.Fatalf("failed to decode JSON: %v (body: %s)", err, res.Body)
	}
	if len(payload.Items) != 1 {
		t.Fatalf("expected 1 published match, got %d (%+v)", len(payload.Items), payload.Items)
	}
	if payload.Items[0].ID != pubMatch.ID || !payload.Items[0].IsPublished {
		t.Fatalf("unexpected search item: %+v", payload.Items[0])
	}

	// Empty query should also succeed and exclude drafts.
	resEmpty := client.ActingAs(&user).
		Get(fmt.Sprintf("/admin/documents/%d/relation-targets", src.ID)).
		AssertOK()

	var emptyPayload struct {
		Items []struct {
			ID          int64 `json:"id"`
			IsPublished bool  `json:"is_published"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(resEmpty.Body), &emptyPayload); err != nil {
		t.Fatalf("failed to decode empty query JSON: %v", err)
	}
	for _, item := range emptyPayload.Items {
		if item.ID == src.ID {
			t.Fatalf("expected source document %d to be excluded from target search", src.ID)
		}
		if item.ID == draftMatch.ID || !item.IsPublished {
			t.Fatalf("expected draft %d to be excluded, got %+v", draftMatch.ID, item)
		}
	}

	// Searching for the source document's own title should not return itself.
	resSelf := client.ActingAs(&user).
		Get(fmt.Sprintf("/admin/documents/%d/relation-targets?q=%s", src.ID, url.QueryEscape("Peraturan Sumber"))).
		AssertOK()
	var selfPayload struct {
		Items []struct {
			ID int64 `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(resSelf.Body), &selfPayload); err != nil {
		t.Fatalf("failed to decode self query JSON: %v", err)
	}
	for _, item := range selfPayload.Items {
		if item.ID == src.ID {
			t.Fatalf("expected source document %d to be excluded when searching its own title", src.ID)
		}
	}
}

func TestAdminDocumentRelationsCRUDAndValidation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user := client.Create(factories.User)
	tests.AssignRole(t, client, &user, "editor", "documents.manage")

	src := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Perda Nomor 1 Tahun 2026",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &src); err != nil {
		t.Fatal(err)
	}

	dst := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "UU Nomor 23 Tahun 2014",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &dst); err != nil {
		t.Fatal(err)
	}

	other := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "PP Nomor 12 Tahun 2019",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &other); err != nil {
		t.Fatal(err)
	}

	// Self-relation rejected.
	client.ActingAs(&user).
		Post(fmt.Sprintf("/admin/documents/%d/relations", src.ID), url.Values{
			"relation_type":      {models.DocumentRelationTypeMengingat},
			"target_document_id": {strconv.FormatInt(src.ID, 10)},
			"context_detail":     {"Pasal 1"},
		}).
		AssertInvalid("target_document_id")

	// Valid create.
	client.ActingAs(&user).
		Post(fmt.Sprintf("/admin/documents/%d/relations", src.ID), url.Values{
			"relation_type":      {models.DocumentRelationTypeMengingat},
			"target_document_id": {strconv.FormatInt(dst.ID, 10)},
			"context_detail":     {"Pasal 5 ayat (1)"},
		}).
		AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", src.ID))

	rel, err := model.Query[models.DocumentRelation]().
		WhereEq("source_document_id", src.ID).
		WhereEq("target_document_id", dst.ID).
		First(ctx)
	if err != nil {
		t.Fatalf("expected created relation, got %v", err)
	}
	if rel.RelationType != models.DocumentRelationTypeMengingat {
		t.Fatalf("expected relation_type MENGINGAT, got %q", rel.RelationType)
	}
	if rel.TargetTitle == nil || *rel.TargetTitle != dst.Title {
		t.Fatalf("expected target_title %q, got %v", dst.Title, rel.TargetTitle)
	}
	if rel.RelationStatus == nil || *rel.RelationStatus != "Mengingat" {
		t.Fatalf("expected relation_status Mengingat, got %v", rel.RelationStatus)
	}
	if rel.ContextDetail == nil || *rel.ContextDetail != "Pasal 5 ayat (1)" {
		t.Fatalf("expected context_detail 'Pasal 5 ayat (1)', got %v", rel.ContextDetail)
	}

	// Duplicate rejected.
	client.ActingAs(&user).
		Post(fmt.Sprintf("/admin/documents/%d/relations", src.ID), url.Values{
			"relation_type":      {models.DocumentRelationTypeMengingat},
			"target_document_id": {strconv.FormatInt(dst.ID, 10)},
		}).
		AssertInvalid("target_document_id")

	// Update outgoing relation.
	client.ActingAs(&user).
		Put(fmt.Sprintf("/admin/documents/%d/relations/%d", src.ID, rel.ID), url.Values{
			"relation_type":      {models.DocumentRelationTypeMemperhatikan},
			"target_document_id": {strconv.FormatInt(other.ID, 10)},
			"context_detail":     {"Pasal 10"},
		}).
		AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", src.ID))

	updated, err := model.Find[models.DocumentRelation](ctx, rel.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.RelationType != models.DocumentRelationTypeMemperhatikan || updated.TargetDocumentID == nil || *updated.TargetDocumentID != other.ID {
		t.Fatalf("expected updated relation, got %+v", updated)
	}

	// Reject PUT on incoming relation from target document.
	client.ActingAs(&user).
		Put(fmt.Sprintf("/admin/documents/%d/relations/%d", other.ID, rel.ID), url.Values{
			"relation_type":      {models.DocumentRelationTypeMengingat},
			"target_document_id": {strconv.FormatInt(src.ID, 10)},
		}).
		AssertInvalid("relation_type")

	// Create a second relation on src and an unrelated relation on other->dst.
	client.ActingAs(&user).
		Post(fmt.Sprintf("/admin/documents/%d/relations", src.ID), url.Values{
			"relation_type":      {models.DocumentRelationTypeMelandasi},
			"target_document_id": {strconv.FormatInt(dst.ID, 10)},
		}).
		AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", src.ID))

	secondRel, err := model.Query[models.DocumentRelation]().
		WhereEq("source_document_id", src.ID).
		WhereEq("relation_type", models.DocumentRelationTypeMelandasi).
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	unrelatedRel := models.DocumentRelation{
		SourceDocumentID: other.ID,
		TargetDocumentID: &dst.ID,
		RelationType:     models.DocumentRelationTypeMengingat,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &unrelatedRel); err != nil {
		t.Fatal(err)
	}

	// Single DELETE.
	client.ActingAs(&user).
		Delete(fmt.Sprintf("/admin/documents/%d/relations/%d", src.ID, rel.ID)).
		AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", src.ID))

	if _, err := model.Find[models.DocumentRelation](ctx, rel.ID); err == nil {
		t.Fatal("expected deleted relation to be gone")
	}

	// Empty bulk-delete should not fail or delete unrelated records.
	client.ActingAs(&user).
		PostJSON(fmt.Sprintf("/admin/documents/%d/relations/bulk-delete", src.ID), map[string]any{
			"ids": []int64{},
		}).
		AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", src.ID))

	// Bulk delete with secondRel.ID and unrelatedRel.ID should only delete secondRel.ID.
	client.ActingAs(&user).
		PostJSON(fmt.Sprintf("/admin/documents/%d/relations/bulk-delete", src.ID), map[string]any{
			"ids": []int64{secondRel.ID, unrelatedRel.ID},
		}).
		AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", src.ID))

	if _, err := model.Find[models.DocumentRelation](ctx, secondRel.ID); err == nil {
		t.Fatal("expected secondRel to be deleted by bulk delete")
	}
	if _, err := model.Find[models.DocumentRelation](ctx, unrelatedRel.ID); err != nil {
		t.Fatal("expected unrelatedRel to remain intact")
	}
}

func TestAdminDocumentRelationsLegacyAndLegislationScoping(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	legGroup := models.DocumentGroupLegislationFormation
	legType := models.DocumentType{
		Code:               "4",
		Name:               "Pembentukan PUU",
		Abbreviation:       "PUU",
		DocumentGroupLabel: &legGroup,
		IsIntegrated:       true,
	}
	if err := model.Create(ctx, &legType); err != nil {
		t.Fatal(err)
	}

	legSubtype := models.DocumentType{
		Code:         "NA",
		ParentID:     &legType.ID,
		Name:         "Naskah Akademik",
		Abbreviation: "NA",
		IsIntegrated: true,
	}
	if err := model.Create(ctx, &legSubtype); err != nil {
		t.Fatal(err)
	}

	regType := models.DocumentType{
		Code:         "1",
		Name:         "Peraturan Perundang-undangan",
		Abbreviation: "PUU1",
		IsIntegrated: true,
	}
	if err := model.Create(ctx, &regType); err != nil {
		t.Fatal(err)
	}

	legDoc := models.Document{
		DocumentTypeCode: models.DocumentTypeMonograph,
		DocumentTypeID:   &legSubtype.ID,
		Title:            "Naskah Akademik Raperda",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &legDoc); err != nil {
		t.Fatal(err)
	}

	nonLegDoc := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		DocumentTypeID:   &regType.ID,
		Title:            "Perda Biasa",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &nonLegDoc); err != nil {
		t.Fatal(err)
	}

	legacyTitle := "Dokumen Lama"
	legacyNote := "Catatan lama"
	legacyRel := models.DocumentRelation{
		SourceDocumentID: legDoc.ID,
		TargetDocumentID: nil,
		RelationType:     "document",
		TargetTitle:      &legacyTitle,
		Note:             &legacyNote,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &legacyRel); err != nil {
		t.Fatal(err)
	}

	legUser := client.Create(factories.User)
	tests.AssignRole(t, client, &legUser, "leg-editor", "legislation.manage")

	// Edit page renders legacy relation and relation_type_options.
	client.ActingAs(&legUser).
		Get(fmt.Sprintf("/admin/legislation/documents/%d/edit", legDoc.ID)).
		AssertOK().
		AssertInertia("admin/documents/Form").
		AssertPropCount("document_relations", 1).
		AssertPropCount("relation_type_options", 6).
		AssertPropCount("change_type_options", 8)

	// Reject PUT edit on legacy relation.
	client.ActingAs(&legUser).
		Put(fmt.Sprintf("/admin/legislation/documents/%d/relations/%d", legDoc.ID, legacyRel.ID), url.Values{
			"relation_type":      {models.DocumentRelationTypeMelandasi},
			"target_document_id": {strconv.FormatInt(nonLegDoc.ID, 10)},
		}).
		AssertInvalid("relation_type")

	// Search & create & delete on legislation document succeeds.
	client.ActingAs(&legUser).
		Get(fmt.Sprintf("/admin/legislation/documents/%d/relation-targets?q=Perda", legDoc.ID)).
		AssertOK()

	client.ActingAs(&legUser).
		Post(fmt.Sprintf("/admin/legislation/documents/%d/relations", legDoc.ID), url.Values{
			"relation_type":      {models.DocumentRelationTypeMelandasi},
			"target_document_id": {strconv.FormatInt(nonLegDoc.ID, 10)},
			"context_detail":     {"Bab II"},
		}).
		AssertRedirect(fmt.Sprintf("/admin/legislation/documents/%d/edit", legDoc.ID))

	createdRel, err := model.Query[models.DocumentRelation]().
		WhereEq("source_document_id", legDoc.ID).
		WhereEq("relation_type", models.DocumentRelationTypeMelandasi).
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&legUser).
		Delete(fmt.Sprintf("/admin/legislation/documents/%d/relations/%d", legDoc.ID, createdRel.ID)).
		AssertRedirect(fmt.Sprintf("/admin/legislation/documents/%d/edit", legDoc.ID))

	// Legislation user cannot access non-legislation document via legislation routes.
	client.ActingAs(&legUser).
		Get(fmt.Sprintf("/admin/legislation/documents/%d/relation-targets?q=Perda", nonLegDoc.ID)).
		AssertStatus(http.StatusNotFound)

	client.ActingAs(&legUser).
		Post(fmt.Sprintf("/admin/legislation/documents/%d/relations", nonLegDoc.ID), url.Values{
			"relation_type":      {models.DocumentRelationTypeMelandasi},
			"target_document_id": {strconv.FormatInt(legDoc.ID, 10)},
		}).
		AssertStatus(http.StatusNotFound)

	// Legislation user cannot access /admin/documents routes without documents.manage.
	client.ActingAs(&legUser).
		Get(fmt.Sprintf("/admin/documents/%d/relation-targets", legDoc.ID)).
		AssertStatus(http.StatusForbidden)
}

package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminDocumentStatusesCRUDAndInverseSync(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user := client.Create(factories.User)
	tests.AssignRole(t, client, &user, "editor", "documents.manage")

	src := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Perda Nomor 2 Tahun 2026",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &src); err != nil {
		t.Fatal(err)
	}

	tgt := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Perda Nomor 1 Tahun 2020",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &tgt); err != nil {
		t.Fatal(err)
	}

	other := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Perda Nomor 3 Tahun 2019",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &other); err != nil {
		t.Fatal(err)
	}

	// Unrelated status row on target should remain untouched by inverse sync/delete.
	unrelatedType := models.DocumentChangeTypeMengubah
	unrelated := models.DocumentStatus{
		DocumentID:       tgt.ID,
		TargetDocumentID: &other.ID,
		RegulationStatus: &unrelatedType,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &unrelated); err != nil {
		t.Fatal(err)
	}

	// Create Mencabut on src -> tgt should get Dicabut Dengan inverse.
	client.ActingAs(&user).
		Post(fmt.Sprintf("/admin/documents/%d/statuses", src.ID), url.Values{
			"regulation_status":  {models.DocumentChangeTypeMencabut},
			"target_document_id": {strconv.FormatInt(tgt.ID, 10)},
			"note":               {"Pasal 10"},
		}).
		AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", src.ID))

	srcRow, err := model.Query[models.DocumentStatus]().
		WhereEq("document_id", src.ID).
		WhereEq("target_document_id", tgt.ID).
		First(ctx)
	if err != nil {
		t.Fatalf("expected source status row: %v", err)
	}
	if srcRow.RegulationStatus == nil || *srcRow.RegulationStatus != models.DocumentChangeTypeMencabut {
		t.Fatalf("expected Mencabut, got %+v", srcRow.RegulationStatus)
	}
	if srcRow.Note == nil || *srcRow.Note != "Pasal 10" {
		t.Fatalf("expected note 'Pasal 10', got %+v", srcRow.Note)
	}

	invRow, err := model.Query[models.DocumentStatus]().
		WhereEq("document_id", tgt.ID).
		WhereEq("target_document_id", src.ID).
		First(ctx)
	if err != nil {
		t.Fatalf("expected inverse status row on target: %v", err)
	}
	if invRow.RegulationStatus == nil || *invRow.RegulationStatus != models.DocumentChangeTypeDicabutDengan {
		t.Fatalf("expected Dicabut Dengan inverse, got %+v", invRow.RegulationStatus)
	}
	if invRow.Note == nil || *invRow.Note != "Pasal 10" {
		t.Fatalf("expected inverse note 'Pasal 10', got %+v", invRow.Note)
	}

	// Duplicate (document_id, target_document_id, regulation_status) returns validation error.
	client.ActingAs(&user).
		Post(fmt.Sprintf("/admin/documents/%d/statuses", src.ID), url.Values{
			"regulation_status":  {models.DocumentChangeTypeMencabut},
			"target_document_id": {strconv.FormatInt(tgt.ID, 10)},
			"note":               {"Duplikat"},
		}).
		AssertInvalid("target_document_id")

	// Update status type from Mencabut -> Mengubah and note -> Pasal 12.
	client.ActingAs(&user).
		Put(fmt.Sprintf("/admin/documents/%d/statuses/%d", src.ID, srcRow.ID), url.Values{
			"regulation_status":  {models.DocumentChangeTypeMengubah},
			"target_document_id": {strconv.FormatInt(tgt.ID, 10)},
			"note":               {"Pasal 12"},
		}).
		AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", src.ID))

	updatedInvRows, err := model.Query[models.DocumentStatus]().
		WhereEq("document_id", tgt.ID).
		WhereEq("target_document_id", src.ID).
		Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(updatedInvRows) != 1 {
		t.Fatalf("expected 1 inverse row after update, got %d", len(updatedInvRows))
	}
	if updatedInvRows[0].RegulationStatus == nil || *updatedInvRows[0].RegulationStatus != models.DocumentChangeTypeDiubahDengan {
		t.Fatalf("expected Diubah Dengan inverse, got %+v", updatedInvRows[0].RegulationStatus)
	}
	if updatedInvRows[0].Note == nil || *updatedInvRows[0].Note != "Pasal 12" {
		t.Fatalf("expected updated inverse note 'Pasal 12', got %+v", updatedInvRows[0].Note)
	}

	// Update again from Mengubah -> Menetapkan.
	client.ActingAs(&user).
		Put(fmt.Sprintf("/admin/documents/%d/statuses/%d", src.ID, srcRow.ID), url.Values{
			"regulation_status":  {models.DocumentChangeTypeMenetapkan},
			"target_document_id": {strconv.FormatInt(tgt.ID, 10)},
			"note":               {"Pasal 15"},
		}).
		AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", src.ID))

	updatedInvRows, err = model.Query[models.DocumentStatus]().
		WhereEq("document_id", tgt.ID).
		WhereEq("target_document_id", src.ID).
		Get(ctx)
	if err != nil || len(updatedInvRows) != 1 {
		t.Fatalf("expected 1 inverse row after second update, got %d (err=%v)", len(updatedInvRows), err)
	}
	if updatedInvRows[0].RegulationStatus == nil || *updatedInvRows[0].RegulationStatus != models.DocumentChangeTypeDitetapkanDengan {
		t.Fatalf("expected Ditetapkan Dengan inverse, got %+v", updatedInvRows[0].RegulationStatus)
	}

	// Delete removes both row and matching inverse, leaving unrelated row intact.
	client.ActingAs(&user).
		Delete(fmt.Sprintf("/admin/documents/%d/statuses/%d", src.ID, srcRow.ID)).
		AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", src.ID))

	if count, err := model.Query[models.DocumentStatus]().WhereEq("id", srcRow.ID).Count(ctx); err != nil || count != 0 {
		t.Fatalf("expected source row deleted, count=%d err=%v", count, err)
	}
	if count, err := model.Query[models.DocumentStatus]().WhereEq("document_id", tgt.ID).WhereEq("target_document_id", src.ID).Count(ctx); err != nil || count != 0 {
		t.Fatalf("expected inverse row deleted, count=%d err=%v", count, err)
	}
	if count, err := model.Query[models.DocumentStatus]().WhereEq("id", unrelated.ID).Count(ctx); err != nil || count != 1 {
		t.Fatalf("expected unrelated row intact, count=%d err=%v", count, err)
	}

	// Bulk delete: create a row, bulk-delete with empty ids first, then valid ID + foreign ID.
	client.ActingAs(&user).
		Post(fmt.Sprintf("/admin/documents/%d/statuses", src.ID), url.Values{
			"regulation_status":  {models.DocumentChangeTypeMengubah},
			"target_document_id": {strconv.FormatInt(tgt.ID, 10)},
			"note":               {"Bulk 1"},
		}).
		AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", src.ID))

	bulkRow, err := model.Query[models.DocumentStatus]().
		WhereEq("document_id", src.ID).
		WhereEq("target_document_id", tgt.ID).
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// Empty ids should not error or delete anything.
	client.ActingAs(&user).
		PostJSON(fmt.Sprintf("/admin/documents/%d/statuses/bulk-delete", src.ID), map[string]any{
			"ids": []int64{},
		}).
		AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", src.ID))

	// Bulk delete with valid ID + foreign ID (unrelated.ID belongs to tgt, not src).
	client.ActingAs(&user).
		PostJSON(fmt.Sprintf("/admin/documents/%d/statuses/bulk-delete", src.ID), map[string]any{
			"ids": []int64{bulkRow.ID, unrelated.ID},
		}).
		AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", src.ID))

	if count, err := model.Query[models.DocumentStatus]().WhereEq("id", bulkRow.ID).Count(ctx); err != nil || count != 0 {
		t.Fatalf("expected bulkRow deleted, count=%d err=%v", count, err)
	}
	if count, err := model.Query[models.DocumentStatus]().WhereEq("document_id", tgt.ID).WhereEq("target_document_id", src.ID).Count(ctx); err != nil || count != 0 {
		t.Fatalf("expected bulkRow inverse deleted, count=%d err=%v", count, err)
	}
	if count, err := model.Query[models.DocumentStatus]().WhereEq("id", unrelated.ID).Count(ctx); err != nil || count != 1 {
		t.Fatalf("expected foreign unrelated row NOT deleted, count=%d err=%v", count, err)
	}
}

func TestAdminDocumentStatusesRevokeAppliesTidakBerlaku(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user := client.Create(factories.User)
	tests.AssignRole(t, client, &user, "editor", "documents.manage")

	berlaku := models.LegalStatus{Name: "Berlaku"}
	if err := model.Create(ctx, &berlaku); err != nil {
		t.Fatal(err)
	}
	tidakBerlaku := models.LegalStatus{Name: "Tidak Berlaku"}
	if err := model.Create(ctx, &tidakBerlaku); err != nil {
		t.Fatal(err)
	}

	src := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Perda Pencabut",
		LegalStatusID:    &berlaku.ID,
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &src); err != nil {
		t.Fatal(err)
	}

	tgt := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Perda Dicabut",
		LegalStatusID:    &berlaku.ID,
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &tgt); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO document_regulations (document_id, last_status) VALUES (?, ?)`, tgt.ID, "Berlaku"); err != nil {
		t.Fatal(err)
	}

	// Creating Mencabut on src targeting tgt updates tgt.LegalStatusID and document_regulations.last_status.
	client.ActingAs(&user).
		Post(fmt.Sprintf("/admin/documents/%d/statuses", src.ID), url.Values{
			"regulation_status":  {models.DocumentChangeTypeMencabut},
			"target_document_id": {strconv.FormatInt(tgt.ID, 10)},
		}).
		AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", src.ID))

	reloadedTgt, err := model.Find[models.Document](ctx, tgt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloadedTgt.LegalStatusID == nil || *reloadedTgt.LegalStatusID != tidakBerlaku.ID {
		t.Fatalf("expected target LegalStatusID=%d, got %+v", tidakBerlaku.ID, reloadedTgt.LegalStatusID)
	}
	tgtReg, err := db.SelectOne[models.DocumentRegulation](ctx, `SELECT * FROM document_regulations WHERE document_id = ?`, tgt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if tgtReg.LastStatus == nil || *tgtReg.LastStatus != "Tidak Berlaku" {
		t.Fatalf("expected target last_status='Tidak Berlaku', got %+v", tgtReg.LastStatus)
	}

	// Deleting the Mencabut row does NOT revert tgt.LegalStatusID.
	stRow, err := model.Query[models.DocumentStatus]().
		WhereEq("document_id", src.ID).
		WhereEq("target_document_id", tgt.ID).
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).
		Delete(fmt.Sprintf("/admin/documents/%d/statuses/%d", src.ID, stRow.ID)).
		AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", src.ID))

	reloadedTgtAfterDelete, err := model.Find[models.Document](ctx, tgt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloadedTgtAfterDelete.LegalStatusID == nil || *reloadedTgtAfterDelete.LegalStatusID != tidakBerlaku.ID {
		t.Fatalf("expected target LegalStatusID to stay %d after delete, got %+v", tidakBerlaku.ID, reloadedTgtAfterDelete.LegalStatusID)
	}

	// Creating Dicabut Dengan on src targeting other updates src.LegalStatusID to Tidak Berlaku.
	other := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Perda Baru",
		LegalStatusID:    &berlaku.ID,
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &other); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).
		Post(fmt.Sprintf("/admin/documents/%d/statuses", src.ID), url.Values{
			"regulation_status":  {models.DocumentChangeTypeDicabutDengan},
			"target_document_id": {strconv.FormatInt(other.ID, 10)},
		}).
		AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", src.ID))

	reloadedSrc, err := model.Find[models.Document](ctx, src.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloadedSrc.LegalStatusID == nil || *reloadedSrc.LegalStatusID != tidakBerlaku.ID {
		t.Fatalf("expected source LegalStatusID=%d, got %+v", tidakBerlaku.ID, reloadedSrc.LegalStatusID)
	}
}

func TestAdminDocumentStatusesLegacyLowercaseNormalization(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user := client.Create(factories.User)
	tests.AssignRole(t, client, &user, "editor", "documents.manage")

	src := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Perda Lama",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &src); err != nil {
		t.Fatal(err)
	}
	tgt := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Perda Pengganti",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &tgt); err != nil {
		t.Fatal(err)
	}

	legacyStatus := "dicabut"
	legacyRow := models.DocumentStatus{
		DocumentID:       src.ID,
		TargetDocumentID: &tgt.ID,
		RegulationStatus: &legacyStatus,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &legacyRow); err != nil {
		t.Fatal(err)
	}
	legacyInverse := "mencabut"
	legacyInvRow := models.DocumentStatus{
		DocumentID:       tgt.ID,
		TargetDocumentID: &src.ID,
		RegulationStatus: &legacyInverse,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &legacyInvRow); err != nil {
		t.Fatal(err)
	}

	// Edit page should expose normalized "Dicabut Dengan" in document_statuses.
	client.ActingAs(&user).
		Get(fmt.Sprintf("/admin/documents/%d/edit", src.ID)).
		AssertOK().
		AssertInertia("admin/documents/Form").
		AssertPropCount("document_statuses", 1).
		AssertProp("document_statuses.0.regulation_status", models.DocumentChangeTypeDicabutDengan)

	// Deleting legacyRow should remove legacyInvRow ('mencabut') on tgt.
	client.ActingAs(&user).
		Delete(fmt.Sprintf("/admin/documents/%d/statuses/%d", src.ID, legacyRow.ID)).
		AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", src.ID))

	if count, err := model.Query[models.DocumentStatus]().WhereEq("id", legacyInvRow.ID).Count(ctx); err != nil || count != 0 {
		t.Fatalf("expected legacy inverse row deleted, count=%d err=%v", count, err)
	}
}

func TestAdminDocumentStatusesLegislationScope(t *testing.T) {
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
		DocumentTypeID:   &legType.ID,
		Title:            "Raperda Tentang Pajak",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &legDoc); err != nil {
		t.Fatal(err)
	}

	nonLegDoc := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		DocumentTypeID:   &regType.ID,
		Title:            "Perda Lama Pajak",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &nonLegDoc); err != nil {
		t.Fatal(err)
	}

	legUser := client.Create(factories.User)
	tests.AssignRole(t, client, &legUser, "leg-editor", "legislation.manage")

	// Create status on legislation document via legislation route.
	client.ActingAs(&legUser).
		Post(fmt.Sprintf("/admin/legislation/documents/%d/statuses", legDoc.ID), url.Values{
			"regulation_status":  {models.DocumentChangeTypeMengubah},
			"target_document_id": {strconv.FormatInt(nonLegDoc.ID, 10)},
			"note":               {"Pasal 1"},
		}).
		AssertRedirect(fmt.Sprintf("/admin/legislation/documents/%d/edit", legDoc.ID))

	// Non-legislation document is 404 under /admin/legislation/documents.
	client.ActingAs(&legUser).
		Post(fmt.Sprintf("/admin/legislation/documents/%d/statuses", nonLegDoc.ID), url.Values{
			"regulation_status":  {models.DocumentChangeTypeMengubah},
			"target_document_id": {strconv.FormatInt(legDoc.ID, 10)},
		}).
		AssertStatus(http.StatusNotFound)
}

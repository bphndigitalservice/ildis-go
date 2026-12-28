package legislation_test

import (
	"testing"

	"app/models"
	"app/services/documenttypes"
	"app/services/legislation"
	"app/tests"
)

func TestResolveRootDocumentTypeCodeUsesPublicCodeForRoot(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	cases := []struct {
		typeID int64
		rootID int64
		code   int16
	}{
		{9, 1, models.DocumentTypeRegulation},
		{64, 2, models.DocumentTypeRegulation},
		{76, 3, models.DocumentTypeRegulation},
		{79, 4, models.DocumentTypeMonograph},
		{105, 5, models.DocumentTypeArticle},
		{92, 6, models.DocumentTypeCourtDecision},
		{1103, 1102, models.DocumentTypeRegulation},
		{1110, 1109, models.DocumentTypeArticle},
	}

	for _, tc := range cases {
		dt, code, err := legislation.ResolveRootDocumentTypeCode(ctx, tc.typeID)
		if err != nil {
			t.Fatalf("type %d: %v", tc.typeID, err)
		}
		if dt.ID != tc.typeID {
			t.Fatalf("type %d returned id %d", tc.typeID, dt.ID)
		}
		want := documenttypes.PublicCodeForRoot(tc.rootID)
		if want != tc.code {
			t.Fatalf("PublicCodeForRoot(%d) = %d, test expected %d", tc.rootID, want, tc.code)
		}
		if code != want {
			t.Fatalf("type %d public code = %d, want %d from root %d", tc.typeID, code, want, tc.rootID)
		}
	}
}

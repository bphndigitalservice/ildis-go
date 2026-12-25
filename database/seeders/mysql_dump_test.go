package seeders

import "testing"

func TestParseMySQLDumpReadsQuotedEscapesAndNulls(t *testing.T) {
	sql := "INSERT INTO `bahasa` (`id`, `name`, `status`) VALUES\n" +
		"(1, 'Indonesia', 'Publish'),\n" +
		"(2, 'O\\'Brien', NULL);\n" +
		"INSERT INTO `frontend_config` (`id`, `isi_konfig`) VALUES\n" +
		"(1, '<h4 style=\\\"color: red;\\\">Tim</h4>');\n"

	tables, err := parseMySQLDump(sql)
	if err != nil {
		t.Fatal(err)
	}
	if len(tables["bahasa"].Rows) != 2 {
		t.Fatalf("bahasa rows = %d", len(tables["bahasa"].Rows))
	}
	if tables["bahasa"].Rows[1]["name"] != "O'Brien" {
		t.Fatalf("escaped name = %#v", tables["bahasa"].Rows[1]["name"])
	}
	if tables["bahasa"].Rows[1]["status"] != nil {
		t.Fatalf("expected NULL status, got %#v", tables["bahasa"].Rows[1]["status"])
	}
	if tables["frontend_config"].Rows[0]["isi_konfig"] != `<h4 style="color: red;">Tim</h4>` {
		t.Fatalf("html value = %#v", tables["frontend_config"].Rows[0]["isi_konfig"])
	}
}

func TestParseLegacyDumpReadsCoreTables(t *testing.T) {
	tables, err := parseMySQLDump(legacySeedSQL)
	if err != nil {
		t.Fatal(err)
	}
	if len(tables["auth_item"].Rows) == 0 {
		t.Fatal("expected auth_item rows")
	}
	if len(tables["bahasa"].Rows) == 0 {
		t.Fatal("expected bahasa rows")
	}
	if len(tables["document"].Rows) == 0 {
		t.Fatal("expected document rows")
	}
	if len(tables["pengarang"].Rows) == 0 {
		t.Fatal("expected pengarang rows")
	}
	if _, ok := tables["user"]; ok {
		t.Fatal("legacy dump should not include user rows")
	}
}

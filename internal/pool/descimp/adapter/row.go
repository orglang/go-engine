package adapter

type importRow struct {
	ImporterDescID string `db:"importer_desc_id"`
	ImporterDescRN int64  `db:"desc_rn"`
	ImportID       string `db:"import_id"`
	ImporteeDescID string `db:"importee_desc_id"`
	ImporteeDescRN int64  `db:"importee_desc_rn"`
}

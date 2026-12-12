package adapter

type importRow struct {
	ImporterDescID string `db:"importer_desc_id"`
	ImporterDescRN int64  `db:"desc_rn"`
	ImportID       string `db:"import_id"`
	ImporteeDescID string `db:"importee_desc_id"`
	ImporteeDescRN int64  `db:"importee_desc_rn"`
	ImporteeDescNS string `db:"importee_desc_ns"`
}

type importeeRootRow struct {
	DescID string `db:"desc_id"`
	DescRN int64  `db:"desc_rn"`
	DescNS string `db:"desc_ns"`
}

type varRecRow struct {
	ImportID       string `db:"import_id"`
	ImporterDescID string `db:"importer_desc_id"`
	ImporterDescRN int64  `db:"importer_desc_rn"`
	ImporteeDescID string `db:"importee_desc_id"`
	ImporteeDescRN int64  `db:"importee_desc_rn"`
	ImporteeDescNS string `db:"importee_desc_ns"`
	AliasQN        string `db:"alias_qn"`
}

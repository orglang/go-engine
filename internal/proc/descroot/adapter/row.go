package adapter

type rootByIDRow struct {
	DescRn int64  `db:"desc_rn"`
	DescNs string `db:"desc_ns"`
}

type rootByNSRow struct {
	DescID string `db:"desc_id"`
	DescRn int64  `db:"desc_rn"`
}

package adapter

const (
	insertImportBindQuery = `
		INSERT INTO proc_desc_binds (bind_qn, bind_id, kind)
		VALUES ($1, $2, 4)
	`
	insertImportRecQuery = `
		INSERT INTO proc_desc_imports (
			import_id,
			importer_desc_id,
			importee_desc_id,
			importee_desc_rn
		)
		VALUES ($1, $2, $3, $4)
	`
	selectImportRecByAliasQNQuery = `
		SELECT
			imp.importer_desc_id,
			importer.desc_rn,
			imp.import_id,
			imp.importee_desc_id,
			imp.importee_desc_rn
		FROM proc_desc_imports imp
		JOIN proc_desc_roots importer
			ON importer.desc_id = imp.importer_desc_id
		JOIN proc_desc_binds bind
			ON bind.bind_id = imp.import_id
			AND bind.kind = 4
		WHERE bind.bind_qn = $1::ltree
	`
	selectImporteeRootRecByAliasQNQuery = `
		SELECT
			root.desc_id,
			root.desc_rn,
			bind.bind_qn::text AS desc_ns
		FROM proc_desc_imports imp
		JOIN proc_desc_binds alias
			ON alias.bind_id = imp.import_id
			AND alias.kind = 4
		JOIN proc_desc_roots root
			ON root.desc_id = imp.importee_desc_id
		JOIN proc_desc_binds bind
			ON bind.bind_id = root.desc_id
			AND bind.kind = 3
		WHERE alias.bind_qn = $1::ltree
	`
)

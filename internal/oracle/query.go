package oracle

func BuildQuery(kind string) (sqlText string, scanMode int, label string) {
	switch kind {
	case "0":
		return `
			SELECT object_name, owner, object_type
			FROM dba_objects
			WHERE object_name LIKE :1
			  AND object_type IN ('TABLE','VIEW','INDEX','PROCEDURE','FUNCTION','PACKAGE','TRIGGER','SYNONYM','TYPE','SEQUENCE','DATABASE LINK')
		`, 3, "OBJECT"
	case "1":
		return `SELECT username FROM dba_users WHERE username LIKE :1`, 1, "USER"
	case "2":
		return `SELECT table_name, owner FROM dba_tables WHERE table_name LIKE :1`, 2, "TABLE"
	case "3":
		return `SELECT view_name, owner FROM dba_views WHERE view_name LIKE :1`, 2, "VIEW"
	case "4":
		return `SELECT index_name, owner FROM dba_indexes WHERE index_name LIKE :1`, 2, "INDEX"
	case "5":
		return `SELECT object_name, owner FROM dba_objects WHERE object_type='PROCEDURE' AND object_name LIKE :1`, 2, "PROCEDURE"
	case "6":
		return `SELECT synonym_name, owner FROM dba_synonyms WHERE synonym_name LIKE :1`, 2, "SYNONYM"
	case "7":
		return `SELECT object_name, owner FROM dba_objects WHERE object_type='PACKAGE' AND object_name LIKE :1`, 2, "PACKAGE"
	case "8":
		return `SELECT sequence_name, owner FROM dba_sequences WHERE sequence_name LIKE :1`, 2, "SEQUENCE"
	case "9":
		return `SELECT object_name, owner FROM dba_objects WHERE object_type='FUNCTION' AND object_name LIKE :1`, 2, "FUNCTION"
	case "10":
		return `SELECT object_name, owner FROM dba_objects WHERE object_type='TRIGGER' AND object_name LIKE :1`, 2, "TRIGGER"
	case "11":
		return `SELECT db_link, host, owner FROM dba_db_links WHERE UPPER(host) LIKE :1`, 4, "DB_LINK"
	case "12":
		return `SELECT type_name, owner FROM dba_types WHERE type_name LIKE :1`, 2, "TYPE"
	default:
		return "", 0, ""
	}
}

package utils

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cmille62/psc-cli/config"
	"github.com/cmille62/psc-cli/types"
)

type LiquibasePSQLFormatter struct{}

func liquibaseSqlFormatter(psc types.PSCResponse) string {
	reader := bufio.NewReader(os.Stdin)
	sqlTablespace, _ := LoadConfigValue(reader, "sql_tablespace", "")
	sqlTableName, _ := LoadConfigValue(reader, "sql_tablename", config.LiquibaseDefaultTableName)

	// Optional tablespace prefix (Oracle syntax)
	tableClause := ""
	if sqlTablespace != "" {
		tableClause = fmt.Sprintf("%s.%s", sqlTablespace, sqlTableName)
	} else {
		tableClause = sqlTableName
	}

	desc := strings.ReplaceAll(psc.PscCodeShortName, "'", "''")

	return fmt.Sprintf(`--liquibase inserting %s into %s
INSERT INTO %s (PSC_CODE, DESCRIPTION)
SELECT '%s', '%s' FROM dual
WHERE NOT EXISTS (SELECT 1 FROM %s WHERE PSC_CODE = '%s');

`, psc.PscCode, tableClause, tableClause, psc.PscCode, desc, tableClause, psc.PscCode)
}

func (j LiquibasePSQLFormatter) Extension() string {
	return "sql"
}

func (j LiquibasePSQLFormatter) Format(data []types.PSCResponse) ([]byte, error) {
	var b strings.Builder

	fmt.Fprintf(&b, `--liquibase formatted sql
--changeset pscloader:Loading PSC Codes
SET DEFINE OFF;

`)
	for _, psc := range data {
		b.WriteString(liquibaseSqlFormatter(psc))
	}
	return []byte(b.String()), nil
}

func (j LiquibasePSQLFormatter) Save(data []types.PSCResponse, abs_path string) error {
	parts := strings.Split(abs_path, string(filepath.Separator))

	var distDir = parts[0]

	if err := os.MkdirAll(distDir, 0755); err != nil {
		return fmt.Errorf("failed to create dist directory: %w", err)
	}

	content, err := j.Format(data)
	if err != nil {
		return err
	}

	return os.WriteFile(abs_path, content, 0644)
}

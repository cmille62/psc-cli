package utils

import (
	"fmt"
	"os"
	"time"

	"github.com/cmille62/psc-cli/config"
)

func BuildFilepath(ext string) string {
	ts := time.Now().Format("20060102-150405") // yyyyMMdd-hhmmss
	return config.OutputDir + string(os.PathSeparator) + fmt.Sprintf("psc-code-%s.%s", ts, ext)
}

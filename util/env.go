package util

import (
	"fmt"
	"os"
)

func GetRequiredEnv(envName string, isImportant bool, defaultValue string, module string) string {

	value := os.Getenv(envName)

	if value == "" && !isImportant {
		value = defaultValue
	}

	if value == "" && isImportant {
		panic(fmt.Sprintf("missing %s env variable %s", module, envName))
	}

	return value
}

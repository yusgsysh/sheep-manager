// Package sheepcode generates the permanent SHEEP-NNN identifier. Codes are
// never reused, including after an animal leaves the flock.
package sheepcode

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
)

const prefix = "SHEEP-"

// Next returns the next unused sheep code. It must be called inside the same
// transaction that inserts the sheep row; the unique index is the final guard.
func Next(ctx context.Context, tx *ent.Tx) (string, error) {
	codes, err := tx.Sheep.Query().Select(sheep.FieldSheepCode).All(ctx)
	if err != nil {
		return "", fmt.Errorf("read sheep codes: %w", err)
	}
	max := 0
	for _, row := range codes {
		if !strings.HasPrefix(row.SheepCode, prefix) {
			continue
		}
		n, err := strconv.Atoi(strings.TrimPrefix(row.SheepCode, prefix))
		if err == nil && n > max {
			max = n
		}
	}
	return fmt.Sprintf("%s%03d", prefix, max+1), nil
}

// Package sheepcode generates the permanent SHEEP-NNN identifier. Codes are
// never reused, including after an animal leaves the flock.
package sheepcode

import (
	"context"
	"fmt"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
)

const (
	prefix     = "SHEEP-"
	sequenceID = 1
)

// Next returns the next unused sheep code. It must be called inside the same
// transaction that inserts the sheep row; the unique index is the final guard.
// The singleton sequence row makes allocation O(1), and updating it in the
// sheep transaction prevents concurrent creators from receiving the same code.
func Next(ctx context.Context, tx *ent.Tx) (string, error) {
	sequence, err := tx.SheepCodeSequence.Get(ctx, sequenceID)
	if err != nil {
		if ent.IsNotFound(err) {
			return "", fmt.Errorf("sheep code sequence is not initialized")
		}
		return "", fmt.Errorf("read sheep code sequence: %w", err)
	}
	if sequence.NextValue <= 0 {
		return "", fmt.Errorf("invalid sheep code sequence value: %d", sequence.NextValue)
	}
	for {
		code := fmt.Sprintf("%s%03d", prefix, sequence.NextValue)
		// The unique index remains the final guard. A point lookup also keeps
		// direct database imports and older test fixtures from causing a
		// collision without scanning the whole sheep table.
		exists, err := tx.Sheep.Query().Where(sheep.SheepCodeEQ(code)).Exist(ctx)
		if err != nil {
			return "", fmt.Errorf("check sheep code: %w", err)
		}
		if !exists {
			if _, err := tx.SheepCodeSequence.UpdateOneID(sequenceID).
				SetNextValue(sequence.NextValue + 1).
				Save(ctx); err != nil {
				return "", fmt.Errorf("advance sheep code sequence: %w", err)
			}
			return code, nil
		}
		sequence.NextValue++
	}
}

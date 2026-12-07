package postgresutils

import "gorm.io/gorm"

func ApplyUniqueConstraints(tx *gorm.DB) error {
	constraintSQL := `
		-- This requires the btree_gist extension for the EXCLUDE constraint
		CREATE EXTENSION IF NOT EXISTS btree_gist;

		-- Add a unique constraint on sequence per ticket type if it doesn't exist
		DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM pg_constraint WHERE conname = 'uq_thresholds_type_of_ticket_id_sequence'
			) THEN
				ALTER TABLE thresholds ADD CONSTRAINT uq_thresholds_type_of_ticket_id_sequence UNIQUE (type_of_ticket_id, sequence);
			END IF;
		END;
		$$;

		-- Add an exclusion constraint to prevent overlapping ranges if it doesn't exist
		DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM pg_constraint WHERE conname = 'ex_thresholds_overlapping_ranges'
			) THEN
				ALTER TABLE thresholds ADD CONSTRAINT ex_thresholds_overlapping_ranges EXCLUDE USING GIST (type_of_ticket_id WITH =, ticket_range WITH &&);
			END IF;
		END;
		$$;
	`

	if err := tx.Exec(constraintSQL).Error; err != nil {
		return err
	}

	return nil
}

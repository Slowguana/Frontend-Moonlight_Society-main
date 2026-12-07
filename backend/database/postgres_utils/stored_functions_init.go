package postgresutils

import (
	"fmt"

	"gorm.io/gorm"
)

func GetArtistByEventFunctionInit(db *gorm.DB) error {
	const createArtistByEventFunctionSQL = `
CREATE OR REPLACE FUNCTION get_artists_by_event(target_event_id UUID)
RETURNS SETOF artists AS $$
BEGIN
    -- Utilizes the optimized EXISTS semi-join
    RETURN QUERY
    SELECT a.*
    FROM artists a
    WHERE EXISTS (
        SELECT 1
        FROM artist_events ae
        WHERE ae.artist_id = a.id
        AND ae.event_id = target_event_id
    );
END;
$$ LANGUAGE plpgsql STABLE;
`

	if err := db.Exec(createArtistByEventFunctionSQL).Error; err != nil {
		return fmt.Errorf("failed to create stored function get_artists_by_event: %w", err)
	}

	return nil
}

func CreateReserveTicketsFunction(db *gorm.DB) error {
	const createFunctionSQL = `
CREATE OR REPLACE FUNCTION reserve_tickets(
    p_type_of_ticket_id UUID,
    p_user_id UUID,
    p_quantity INT
)
RETURNS TABLE(
    reservation_id UUID,
    price_in_cents BIGINT,
    expires_at TIMESTAMPTZ
) AS $$
DECLARE
    v_event_id UUID;
    v_existing_reservations INT;
    v_max_reservations INT := 5;
    v_sold_count INT;
    v_reserved_count INT;
    v_total_count INT;
		v_target_threshold_id UUID;
    v_current_threshold RECORD;
    v_next_threshold RECORD;
    v_new_reservation_id UUID;
    v_loop_count INT;
BEGIN
    -- First, perform cleanup of any expired reservations to ensure data consistency.
    PERFORM cleanup_expired_reservations();

    -- Validate quantity
    IF p_quantity <= 0 OR p_quantity > v_max_reservations THEN
        RAISE EXCEPTION 'Quantity must be between 1 and %.', v_max_reservations;
    END IF;

    -- Check user's existing reservations
    SELECT count(*) INTO v_existing_reservations FROM ticket_reservations
    WHERE user_id = p_user_id;

    IF (v_existing_reservations + p_quantity) > v_max_reservations THEN
        RAISE EXCEPTION 'Reservation limit of % tickets exceeded.', v_max_reservations;
    END IF;

    -- Lock the ticket type row to prevent race conditions
    SELECT event_id, tickets_sold_count, tickets_reserved_count, current_threshold_id
    INTO v_event_id, v_sold_count, v_reserved_count, v_target_threshold_id
    FROM type_of_tickets WHERE id = p_type_of_ticket_id FOR UPDATE;
    
    IF NOT FOUND THEN RAISE EXCEPTION 'Ticket type % not found.', p_type_of_ticket_id; END IF;

		SELECT * INTO v_current_threshold FROM thresholds WHERE id = v_target_threshold_id;

		IF NOT FOUND THEN RAISE EXCEPTION 'Threshold % not found', v_target_threshold_id; END IF;

    -- Get the current pricing threshold
    SELECT * INTO v_current_threshold FROM thresholds WHERE id = v_current_threshold.id;
    IF NOT FOUND THEN RAISE EXCEPTION 'Active price threshold not found for ticket type %.', p_type_of_ticket_id; END IF;
    
    v_total_count := v_sold_count + v_reserved_count;

    -- Check if the requested quantity exceeds the current pricing tier
    IF upper(v_current_threshold.ticket_range) IS NOT NULL AND (v_total_count + p_quantity) > upper(v_current_threshold.ticket_range) THEN
        RAISE EXCEPTION 'Only % tickets remain at the current price of %. Please try reserving a lower quantity.', 
            upper(v_current_threshold.ticket_range) - v_total_count, 
            v_current_threshold.price_in_cents / 100.0;
    END IF;

    -- Create a reservation for each ticket requested
    FOR v_loop_count IN 1..p_quantity LOOP
        INSERT INTO ticket_reservations (type_of_ticket_id, event_id, user_id, expires_at, price_in_cents)
        VALUES (p_type_of_ticket_id, v_event_id, p_user_id, NOW() + INTERVAL '15 minutes', v_current_threshold.price_in_cents)
        RETURNING id INTO v_new_reservation_id;
        
        RETURN QUERY SELECT v_new_reservation_id, v_current_threshold.price_in_cents, (NOW() + INTERVAL '15 minutes');
    END LOOP;

    -- Update the reserved count on the ticket type
    UPDATE type_of_tickets SET tickets_reserved_count = tickets_reserved_count + p_quantity WHERE id = p_type_of_ticket_id;

    -- If the current tier is now full, advance to the next pricing threshold
    IF (v_total_count + p_quantity) >= upper(v_current_threshold.ticket_range) THEN
        SELECT * INTO v_next_threshold FROM thresholds
        WHERE type_of_ticket_id = p_type_of_ticket_id AND sequence = v_current_threshold.sequence + 1;

        IF FOUND THEN
            UPDATE type_of_tickets SET current_threshold_id = v_next_threshold.id WHERE id = p_type_of_ticket_id;
        END IF;
    END IF;

END;
$$ LANGUAGE plpgsql;`

	if err := db.Exec(createFunctionSQL).Error; err != nil {
		return fmt.Errorf("failed to create stored function reserve_tickets: %w", err)
	}
	return nil
}

// CreateCleanupExpiredReservationsFunction sets up the helper function to clean up expired reservations.
// This function is called by reserve_tickets.
func CreateCleanupExpiredReservationsFunction(db *gorm.DB) error {
	const createFunctionSQL = `
CREATE OR REPLACE FUNCTION cleanup_expired_reservations()
RETURNS void AS $$
DECLARE
    v_type_of_ticket_id UUID;
    v_sold_count INT;
    v_reserved_count INT;
    v_total_count INT;
    v_current_threshold_id UUID; -- Variable to fix the assignment error
    v_current_threshold RECORD;
    v_target_threshold RECORD;
BEGIN
    -- 1. Identify and delete expired rows
    -- Using a CTE to identify affected types efficiently
    CREATE TEMP TABLE affected_ticket_types (id UUID PRIMARY KEY) ON COMMIT DROP;

    WITH deleted_rows AS (
        DELETE FROM ticket_reservations WHERE expires_at < NOW() RETURNING type_of_ticket_id
    )
    INSERT INTO affected_ticket_types (id) 
    SELECT DISTINCT type_of_ticket_id FROM deleted_rows;

    -- 2. Process each affected ticket type
    FOR v_type_of_ticket_id IN SELECT id FROM affected_ticket_types LOOP
        
        -- Lock row and get scalar ID
        SELECT tickets_sold_count, current_threshold_id 
        INTO v_sold_count, v_current_threshold_id
        FROM type_of_tickets WHERE id = v_type_of_ticket_id FOR UPDATE;

        -- Recalculate reserved count
        SELECT COUNT(*) INTO v_reserved_count 
        FROM ticket_reservations WHERE type_of_ticket_id = v_type_of_ticket_id;
        
        UPDATE type_of_tickets SET tickets_reserved_count = v_reserved_count 
        WHERE id = v_type_of_ticket_id;

        v_total_count := v_sold_count + v_reserved_count;

        -- 3. Find the correct threshold for the new total count
        -- Instead of moving back by 1 sequence, find exactly where v_total_count fits.
        -- This handles cases where total count drops significantly.
        SELECT * INTO v_target_threshold 
        FROM thresholds 
        WHERE type_of_ticket_id = v_type_of_ticket_id 
          AND v_total_count <@ ticket_range; -- Using the "element is contained by range" operator

        IF FOUND AND v_target_threshold.id != v_current_threshold_id THEN
            UPDATE type_of_tickets 
            SET current_threshold_id = v_target_threshold.id 
            WHERE id = v_type_of_ticket_id;
        END IF;
        
    END LOOP;
END;
$$ LANGUAGE plpgsql;`

	if err := db.Exec(createFunctionSQL).Error; err != nil {
		return fmt.Errorf("failed to create stored function cleanup_expired_reservations: %w", err)
	}
	return nil
}

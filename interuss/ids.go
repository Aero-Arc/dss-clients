package interuss

import (
	"github.com/Aero-Arc/dss-clients/interuss/gen/ridv1"
	"github.com/Aero-Arc/dss-clients/interuss/gen/ridv2"
	"github.com/Aero-Arc/dss-clients/interuss/gen/scdv1"
	"github.com/google/uuid"
)

// SCDSubscriptionID parses a UUID string into the generated SCD SubscriptionID type.
func SCDSubscriptionID(value string) (scdv1.SubscriptionID, error) {
	var id scdv1.SubscriptionID

	parsed, err := uuid.Parse(value)
	if err != nil {
		return id, err
	}
	if err := id.FromUUIDv4Format(parsed); err != nil {
		return id, err
	}

	return id, nil
}

// SCDEntityID parses a UUID string into the generated SCD EntityID type.
func SCDEntityID(value string) (scdv1.EntityID, error) {
	var id scdv1.EntityID

	parsed, err := uuid.Parse(value)
	if err != nil {
		return id, err
	}
	if err := id.FromUUIDv4Format(parsed); err != nil {
		return id, err
	}

	return id, nil
}

// RIDv1EntityUUID parses a UUID string into the generated RID v1 EntityUUID type.
func RIDv1EntityUUID(value string) (ridv1.EntityUUID, error) {
	var id ridv1.EntityUUID

	parsed, err := uuid.Parse(value)
	if err != nil {
		return id, err
	}
	if err := id.FromUUIDv4(ridv1.UUIDv4(parsed.String())); err != nil {
		return id, err
	}

	return id, nil
}

// RIDv1SubscriptionUUID parses a UUID string into the generated RID v1 SubscriptionUUID type.
func RIDv1SubscriptionUUID(value string) (ridv1.SubscriptionUUID, error) {
	var id ridv1.SubscriptionUUID

	parsed, err := uuid.Parse(value)
	if err != nil {
		return id, err
	}
	if err := id.FromUUIDv4(ridv1.UUIDv4(parsed.String())); err != nil {
		return id, err
	}

	return id, nil
}

// RIDv2EntityUUID parses a UUID string into the generated RID v2 EntityUUID type.
func RIDv2EntityUUID(value string) (ridv2.EntityUUID, error) {
	var id ridv2.EntityUUID

	parsed, err := uuid.Parse(value)
	if err != nil {
		return id, err
	}
	if err := id.FromUUIDv4(ridv2.UUIDv4(parsed.String())); err != nil {
		return id, err
	}

	return id, nil
}

// RIDv2SubscriptionUUID parses a UUID string into the generated RID v2 SubscriptionUUID type.
func RIDv2SubscriptionUUID(value string) (ridv2.SubscriptionUUID, error) {
	var id ridv2.SubscriptionUUID

	parsed, err := uuid.Parse(value)
	if err != nil {
		return id, err
	}
	if err := id.FromUUIDv4(ridv2.UUIDv4(parsed.String())); err != nil {
		return id, err
	}

	return id, nil
}

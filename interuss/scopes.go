package interuss

import "strings"

// Scope is an OAuth scope used by InterUSS DSS APIs.
type Scope string

const (
	ScopeUTMStrategicCoordination   Scope = "utm.strategic_coordination"
	ScopeUTMConstraintManagement    Scope = "utm.constraint_management"
	ScopeUTMConstraintProcessing    Scope = "utm.constraint_processing"
	ScopeUTMConformanceMonitoringSA Scope = "utm.conformance_monitoring_sa"
	ScopeUTMAvailabilityArbitration Scope = "utm.availability_arbitration"

	ScopeDSSReadIdentificationServiceAreas  Scope = "dss.read.identification_service_areas"
	ScopeDSSWriteIdentificationServiceAreas Scope = "dss.write.identification_service_areas"

	ScopeRIDDisplayProvider Scope = "rid.display_provider"
	ScopeRIDServiceProvider Scope = "rid.service_provider"

	ScopeInterUSSPoolStatusRead           Scope = "interuss.pool_status.read"
	ScopeInterUSSPoolStatusHeartbeatWrite Scope = "interuss.pool_status.heartbeat.write"
)

func (s Scope) String() string {
	return string(s)
}

// JoinScopes returns a space-separated OAuth scope value.
func JoinScopes(scopes ...Scope) Scope {
	values := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		if scope == "" {
			continue
		}
		values = append(values, string(scope))
	}
	return Scope(strings.Join(values, " "))
}

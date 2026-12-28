package queries

import (
	_ "embed"
)

//go:embed attach_evidence_to_nearby_incidents.sql
var AttachEvidenceToNearbyIncidentsQuery string

//go:embed close_open_incidents.sql
var CloseOpenIncidentsQuery string

//go:embed get_incident.sql
var GetIncidentQuery string

//go:embed get_state.sql
var GetStateQuery string

//go:embed has_incident_near.sql
var HasIncidentNearQuery string

//go:embed insert_evidence.sql
var InsertEvidenceQuery string

//go:embed list_evidence.sql
var ListEvidenceQuery string

//go:embed list_incidents.sql
var ListIncidentsQuery string

//go:embed list_latest_incident_by_kind.sql
var ListLatestIncidentByKindQuery string

//go:embed mark_running.sql
var MarkRunningQuery string

//go:embed mark_stopped.sql
var MarkStoppedQuery string

//go:embed summarize_incidents.sql
var SummarizeIncidentsQuery string

//go:embed update_last_event_record_id.sql
var UpdateLastEventRecordIDQuery string

//go:embed upsert_incident.sql
var UpsertIncidentQuery string

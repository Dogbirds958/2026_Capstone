package phi

// phi
type EntityType string

const (
	EntityName            EntityType = "NAME"
	EntityRRN             EntityType = "RRN"
	EntityPhone           EntityType = "PHONE"
	EntityEmail           EntityType = "EMAIL"
	EntityIP              EntityType = "IP"
	EntityPatientID       EntityType = "PATIENT_ID"
	EntityMedicalRecordID EntityType = "MEDICAL_RECORD_ID"
	EntityAge             EntityType = "AGE"
	EntityDate            EntityType = "DATE"
	EntityLocation        EntityType = "LOCATION"
	EntityProfession      EntityType = "PROFESSION"
)

type Entity struct {
	Type       EntityType `json:"type"`
	Start      int        `json:"start"`
	End        int        `json:"end"`
	Confidence float64    `json:"confidence"`
	Source     string     `json:"source"`
}

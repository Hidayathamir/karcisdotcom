package column

type Column string

func (c Column) Str() string {
	return string(c)
}

func (c Column) Eq(value any) (string, any) {
	return string(c) + " = ?", value
}

func (c Column) In(value any) (string, any) {
	return string(c) + " IN ?", value
}

const (
	ID                Column = "id"
	CreatedAt         Column = "created_at"
	Username          Column = "username"
	Status            Column = "status"
	VerificationToken Column = "verification_token"
)

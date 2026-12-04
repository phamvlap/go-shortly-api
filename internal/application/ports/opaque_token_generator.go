package ports

type OpaqueTokenGenerator interface {
	Generate() (raw string, hash []byte, err error)
	Hash(raw string) []byte
}

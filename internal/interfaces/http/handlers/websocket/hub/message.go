package hub

type Message struct {
	Group string
	Role  string
	Data  []byte
}
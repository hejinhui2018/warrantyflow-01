package storage

type BlobStore interface {
	Put(string, []byte)
	Get(string) ([]byte, bool)
}

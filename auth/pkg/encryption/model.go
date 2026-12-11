package encryption

type KeyGetter interface {
	Get(envName string) (string, error)
}

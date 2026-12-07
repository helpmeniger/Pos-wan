//go:build !windows

package secrets

// Default returns the platform protector (AES key file outside Windows).
func Default(keyFile string) (Protector, error) { return NewAES(keyFile) }

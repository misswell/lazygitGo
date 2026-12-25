package app

import "github.com/egoist/mygo"

// scopedKeychain keeps every secret operation inside one service. ugitgo does
// not read, copy, or delete credentials stored by another application, even
// when an account name matches, so the previous application's credentials
// remain untouched.
type scopedKeychain struct {
	current sshKeychain
}

func (k scopedKeychain) Set(account string, value []byte) error {
	return k.current.Set(account, value)
}

func (k scopedKeychain) Get(account string) ([]byte, error) {
	return k.current.Get(account)
}

func (k scopedKeychain) Delete(account string) error {
	return k.current.Delete(account)
}

// appKeychainFor keeps the service boundary injectable for tests that use a
// fake keychain instead of touching the operating system's credential store.
func appKeychainFor(current sshKeychain) sshKeychain {
	return scopedKeychain{current: current}
}

func appKeychain() sshKeychain {
	return appKeychainFor(mygoKeychain{mygo.Secrets})
}

// mygoKeychain is mygo's secret store as the profile store uses it: Set takes
// no options there, whatever mygo's takes.
type mygoKeychain struct{ mygo.SecretsModule }

func (k mygoKeychain) Set(account string, value []byte) error {
	return k.SecretsModule.Set(account, value)
}

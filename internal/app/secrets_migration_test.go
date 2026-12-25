package app

import (
	"errors"
	"testing"

	"github.com/egoist/mygo"
)

type memoryKeychain struct {
	values                    map[string]string
	getErr, setErr, deleteErr error
	reads, deletes            int
}

func newMemoryKeychain(values map[string]string) *memoryKeychain {
	if values == nil {
		values = map[string]string{}
	}
	return &memoryKeychain{values: values}
}

func (k *memoryKeychain) Set(account string, value []byte) error {
	if k.setErr != nil {
		return k.setErr
	}
	k.values[account] = string(value)
	return nil
}

func (k *memoryKeychain) Get(account string) ([]byte, error) {
	k.reads++
	if k.getErr != nil {
		return nil, k.getErr
	}
	value, ok := k.values[account]
	if !ok {
		return nil, mygo.ErrSecretNotFound
	}
	return []byte(value), nil
}

func (k *memoryKeychain) Delete(account string) error {
	k.deletes++
	if k.deleteErr != nil {
		return k.deleteErr
	}
	delete(k.values, account)
	return nil
}

func TestKeychainOnlyTouchesTheCurrentService(t *testing.T) {
	current := newMemoryKeychain(map[string]string{"token": "current"})
	legacy := newMemoryKeychain(map[string]string{"token": "legacy", "legacy-only": "old"})
	keychain := appKeychainFor(current)

	if err := keychain.Delete("token"); err != nil {
		t.Fatalf("Delete = %v", err)
	}
	if _, ok := current.values["token"]; ok {
		t.Fatal("Delete left the current service's secret in place")
	}
	if _, err := keychain.Get("token"); !errors.Is(err, mygo.ErrSecretNotFound) {
		t.Fatalf("Get after Delete = %v, want not found", err)
	}
	if _, err := keychain.Get("legacy-only"); !errors.Is(err, mygo.ErrSecretNotFound) {
		t.Fatalf("Get of an unsaved secret = %v, want not found", err)
	}
	if legacy.values["token"] != "legacy" || legacy.values["legacy-only"] != "old" {
		t.Fatalf("legacy credentials changed: %v", legacy.values)
	}
	if legacy.reads != 0 || legacy.deletes != 0 {
		t.Fatalf("legacy service touched: reads=%d deletes=%d", legacy.reads, legacy.deletes)
	}

	if err := keychain.Set("token", []byte("fresh")); err != nil {
		t.Fatalf("Set = %v", err)
	}
	if value, err := keychain.Get("token"); err != nil || string(value) != "fresh" {
		t.Fatalf("Get after Set = %q, %v", value, err)
	}
	if current.deletes != 1 {
		t.Fatalf("current service deletes = %d, want 1", current.deletes)
	}
}

func TestKeychainReportsCurrentServiceErrors(t *testing.T) {
	unavailable := errors.New("unavailable")
	t.Run("get", func(t *testing.T) {
		current := newMemoryKeychain(nil)
		current.getErr = unavailable
		if _, err := appKeychainFor(current).Get("token"); !errors.Is(err, unavailable) {
			t.Fatalf("Get = %v, want %v", err, unavailable)
		}
	})
	t.Run("set", func(t *testing.T) {
		current := newMemoryKeychain(nil)
		current.setErr = unavailable
		if err := appKeychainFor(current).Set("token", []byte("value")); !errors.Is(err, unavailable) {
			t.Fatalf("Set = %v, want %v", err, unavailable)
		}
	})
	t.Run("delete", func(t *testing.T) {
		current := newMemoryKeychain(nil)
		current.deleteErr = unavailable
		if err := appKeychainFor(current).Delete("token"); !errors.Is(err, unavailable) {
			t.Fatalf("Delete = %v, want %v", err, unavailable)
		}
	})
}

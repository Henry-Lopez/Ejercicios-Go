package jwtkm

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwk"
)

type KeyManager struct {
	log      *slog.Logger
	mu       sync.RWMutex
	keys     []jwk.Key // lista de claves activas
	active   jwk.Key   // clave actual (para firmar)
	interval time.Duration
	stop     chan struct{}
}

func NewKeyManager(log *slog.Logger, rotateEvery time.Duration) (*KeyManager, error) {
	k := &KeyManager{
		log:      log,
		interval: rotateEvery,
		stop:     make(chan struct{}),
	}
	if err := k.generateNewKey(); err != nil {
		return nil, err
	}
	go k.autoRotate()
	return k, nil
}

func (k *KeyManager) generateNewKey() error {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}

	jwkKey, err := jwk.FromRaw(priv)
	if err != nil {
		return err
	}

	jwkKey.Set(jwk.KeyIDKey, randomKID())
	jwkKey.Set(jwk.AlgorithmKey, "RS256")
	jwkKey.Set(jwk.KeyUsageKey, "sig")

	k.mu.Lock()
	defer k.mu.Unlock()

	k.active = jwkKey
	k.keys = append([]jwk.Key{jwkKey}, k.keys...) // la nueva al inicio

	k.log.Info("generated new signing key", "kid", jwkKey.KeyID())
	return nil
}

func (k *KeyManager) autoRotate() {
	t := time.NewTicker(k.interval)
	for {
		select {
		case <-t.C:
			k.generateNewKey()
		case <-k.stop:
			return
		}
	}
}

func (k *KeyManager) ActivePrivateKey() jwk.Key {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.active
}

func (k *KeyManager) PublicJWKS() map[string]any {
	k.mu.RLock()
	defer k.mu.RUnlock()

	pubset := jwk.NewSet()
	for _, key := range k.keys {
		pub, _ := key.PublicKey()
		pubset.AddKey(pub)
	}
	data, _ := json.Marshal(pubset)
	out := map[string]any{}
	_ = json.Unmarshal(data, &out)
	return out
}

func (k *KeyManager) Close() {
	close(k.stop)
}

// PublicKeyByKID devuelve la key pública por kid o nil.
func (k *KeyManager) PublicKeyByKID(kid string) jwk.Key {
	k.mu.RLock()
	defer k.mu.RUnlock()
	for _, key := range k.keys {
		if key.KeyID() == kid {
			pub, _ := key.PublicKey()
			return pub
		}
	}
	return nil
}

// AllPublicKeys devuelve todas las públicas actuales (rotadas, activas y previas).
func (k *KeyManager) AllPublicKeys() []jwk.Key {
	k.mu.RLock()
	defer k.mu.RUnlock()
	out := make([]jwk.Key, 0, len(k.keys))
	for _, key := range k.keys {
		pub, _ := key.PublicKey()
		out = append(out, pub)
	}
	return out
}

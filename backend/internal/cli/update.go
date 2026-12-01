package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"runtime"
)

// outdatedError es el pmt que no coincide con el que sirve el servidor.
type outdatedError struct{ install string }

func (e outdatedError) Error() string {
	return "tu pmt no es el que sirve el servidor y necesita actualizarse. Corre:\n\n  " + e.install + "\n\ny vuelve a correr el comando"
}

// checkVersion manda el SHA-256 de este pmt al servidor, que lo compara con el
// binario que sirve. Si no coinciden, devuelve outdatedError con el comando
// para instalarlo. Si no se puede verificar (sin binario propio legible, sin
// servidor o sin binarios en él), avisa y deja seguir.
func (a *App) checkVersion(ctx context.Context, api client) error {
	exe, err := a.Executable()
	if err != nil {
		return nil
	}
	sum, err := fileSHA256(exe)
	if err != nil {
		return nil
	}
	q := url.Values{"binario": {"pmt-" + runtime.GOOS + "-" + runtime.GOARCH}, "sha256": {sum}}
	var res struct {
		Current bool   `json:"current"`
		Install string `json:"install"`
	}
	if err := api.do(ctx, http.MethodGet, "/descargas/verificar?"+q.Encode(), nil, &res); err != nil {
		fmt.Fprintf(a.Stderr, "Aviso: no pude verificar si tu pmt está al día: %s\n", err)
		return nil
	}
	if !res.Current {
		return outdatedError{install: res.Install}
	}
	return nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

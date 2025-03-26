// SPDX-License-Identifier: (Apache-2.0 OR MIT)

package jwks

import (
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"gitlab.com/ecp-ci/gljobctx-go/internal/rules"
	"gitlab.com/ecp-ci/gljobctx-go/internal/web"
)

const (
	maxRetry  = 1
	waitRetry = 5 * time.Second
)

type Header struct {
	Alg string `json:"alg" validate:"startswith=RS,len=5,alphanum"`
	Kid string `json:"kid" validate:"kid"`
	Typ string `json:"typ" validate:"eq=JWT"`
}

type WebKey struct {
	Alg string    `json:"alg"`
	Kty string    `json:"kty"`
	Kid string    `json:"kid"`
	E   *exponent `json:"e"`
	N   *modulus  `json:"n"`
}

type WebKeySet struct {
	Keys []WebKey `json:"keys"`
}

func FetchKey(client web.Client, url, kid, alg string) (*rsa.PublicKey, error) {
	jwks := WebKeySet{}
	var err error

	for range maxRetry {
		err = client.GetJSON(url, map[string]string{}, &jwks)
		if err == nil {
			break
		}
		time.Sleep(waitRetry)
	}
	if err != nil {
		return nil, err
	}

	key := jwks.findFirstKey(kid)

	if key == (WebKey{}) {
		return nil, fmt.Errorf("no matching entry for kid %s found", kid)
	}
	if key.Alg != alg {
		return nil, fmt.Errorf(
			"algorithm expected by JWKS (%s) does not match JWT (%s)",
			key.Alg,
			alg,
		)
	}

	return key.establishRSA()
}

func CheckHeader(encoded string) (Header, error) {
	type noClaims struct {
		jwt.RegisteredClaims
	}

	tkn, _, err := jwt.NewParser().ParseUnverified(encoded, &noClaims{})
	if err != nil {
		return Header{}, err
	}

	h := Header{
		Alg: safeStrInterface(tkn.Header["alg"]),
		Kid: safeStrInterface(tkn.Header["kid"]),
		Typ: safeStrInterface(tkn.Header["typ"]),
	}

	v := rules.NewValidator()

	return h, v.Struct(h)
}

func (wks WebKeySet) findFirstKey(kid string) WebKey {
	for _, k := range wks.Keys {
		if k.Kid == kid {
			return k
		}
	}

	return WebKey{}
}

type modulus struct {
	data *big.Int
}

func (m *modulus) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	buf, err := decodeBase64(s)
	if err != nil {
		return err
	}

	m.data = new(big.Int).SetBytes(buf)

	return nil
}

type exponent struct {
	data int
}

func (e *exponent) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	buf, err := decodeBase64(s)
	if err != nil {
		return err
	}
	e.data = int(new(big.Int).SetBytes(buf).Int64())

	return nil
}

func (wk WebKey) establishRSA() (*rsa.PublicKey, error) {
	if wk.N == nil || wk.E == nil {
		return nil, errors.New("failed to identify public key, verify JWKS algorithm type")
	}

	return &rsa.PublicKey{
		N: wk.N.data,
		E: wk.E.data,
	}, nil
}

//

func safeStrInterface(i interface{}) string {
	if s, ok := i.(string); ok {
		return s
	}

	return ""
}

func decodeBase64(encoded string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(encoded)
}
